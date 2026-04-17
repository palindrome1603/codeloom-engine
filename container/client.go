package container

import (
	"context"
	"fmt"
	"io"

	"github.com/docker/docker/api/types/container"
	imagetype "github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
)

// Client wraps Docker client for container operations
type Client struct {
	docker *client.Client
}

// NewClient creates a new container client
func NewClient() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create docker client: %w", err)
	}

	return &Client{docker: cli}, nil
}

// Close closes the Docker client
func (c *Client) Close() error {
	return c.docker.Close()
}

// CreateContainer creates a new container
func (c *Client) CreateContainer(ctx context.Context, config *ContainerConfig) (string, error) {
	// Pull image if not exists
	if err := c.pullImageIfNeeded(ctx, config.Image); err != nil {
		return "", err
	}

	// Create container
	resp, err := c.docker.ContainerCreate(ctx,
		&container.Config{
			Image:        config.Image,
			Cmd:          config.Command,
			WorkingDir:   config.WorkingDir,
			Env:          config.Env,
			AttachStdout: true,
			AttachStderr: true,
		},
		&container.HostConfig{
			Resources: container.Resources{
				Memory:   config.Memory,
				NanoCPUs: config.CPUQuota,
			},
			Binds: config.Volumes,
		},
		nil,
		nil,
		config.Name,
	)
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	return resp.ID, nil
}

// StartContainer starts a container
func (c *Client) StartContainer(ctx context.Context, containerID string) error {
	if err := c.docker.ContainerStart(ctx, containerID, container.StartOptions{}); err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	}
	return nil
}

// StopContainer stops a container
func (c *Client) StopContainer(ctx context.Context, containerID string, timeout int) error {
	stopTimeout := timeout
	if err := c.docker.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &stopTimeout}); err != nil {
		return fmt.Errorf("failed to stop container: %w", err)
	}
	return nil
}

// RemoveContainer removes a container
func (c *Client) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	if err := c.docker.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: force}); err != nil {
		return fmt.Errorf("failed to remove container: %w", err)
	}
	return nil
}

// ExecuteCommand executes a command in a running container
func (c *Client) ExecuteCommand(ctx context.Context, containerID string, cmd []string) (string, error) {
	execConfig := container.ExecOptions{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
	}

	execID, err := c.docker.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return "", fmt.Errorf("failed to create exec: %w", err)
	}

	resp, err := c.docker.ContainerExecAttach(ctx, execID.ID, container.ExecStartOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to attach exec: %w", err)
	}
	defer resp.Close()

	output, err := io.ReadAll(resp.Reader)
	if err != nil {
		return "", fmt.Errorf("failed to read output: %w", err)
	}

	return string(output), nil
}

// ContainerLogs gets logs from a container
func (c *Client) ContainerLogs(ctx context.Context, containerID string) (string, error) {
	options := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	}

	reader, err := c.docker.ContainerLogs(ctx, containerID, options)
	if err != nil {
		return "", fmt.Errorf("failed to get logs: %w", err)
	}
	defer reader.Close()

	logs, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read logs: %w", err)
	}

	return string(logs), nil
}

func (c *Client) pullImageIfNeeded(ctx context.Context, image string) error {
	// Check if image exists
	_, _, err := c.docker.ImageInspectWithRaw(ctx, image)
	if err == nil {
		return nil // Image already exists
	}

	// Pull image
	reader, err := c.docker.ImagePull(ctx, image, imagetype.PullOptions{})
	if err != nil {
		return fmt.Errorf("failed to pull image: %w", err)
	}
	defer reader.Close()

	// Wait for pull to complete
	_, err = io.Copy(io.Discard, reader)
	return err
}
