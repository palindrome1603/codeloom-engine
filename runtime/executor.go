package runtime

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Executor executes commands in the detected runtime
type Executor struct {
	runtime   *Runtime
	containerID string
}

// NewExecutor creates a new runtime executor
func NewExecutor(runtime *Runtime, containerID string) *Executor {
	return &Executor{
		runtime:     runtime,
		containerID: containerID,
	}
}

// InstallDependencies installs project dependencies
func (e *Executor) InstallDependencies(ctx context.Context) (string, error) {
	var cmd *exec.Cmd

	switch e.runtime.Name {
	case "nodejs":
		cmd = exec.CommandContext(ctx, e.runtime.PackageManager, "install")
	case "python":
		if e.runtime.PackageManager == "poetry" {
			cmd = exec.CommandContext(ctx, "poetry", "install")
		} else {
			cmd = exec.CommandContext(ctx, "pip", "install", "-r", "requirements.txt")
		}
	case "go":
		cmd = exec.CommandContext(ctx, "go", "mod", "download")
	case "rust":
		cmd = exec.CommandContext(ctx, "cargo", "fetch")
	case "java":
		if e.runtime.PackageManager == "maven" {
			cmd = exec.CommandContext(ctx, "mvn", "dependency:resolve")
		} else {
			cmd = exec.CommandContext(ctx, "gradle", "dependencies")
		}
	case "ruby":
		cmd = exec.CommandContext(ctx, "bundle", "install")
	default:
		return "", fmt.Errorf("unsupported runtime: %s", e.runtime.Name)
	}

	output, err := cmd.CombinedOutput()
	return string(output), err
}

// Build builds the project
func (e *Executor) Build(ctx context.Context) (string, error) {
	if e.runtime.BuildCommand == "" {
		return "No build command configured", nil
	}

	parts := strings.Fields(e.runtime.BuildCommand)
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)

	output, err := cmd.CombinedOutput()
	return string(output), err
}

// Run runs the project
func (e *Executor) Run(ctx context.Context, args ...string) (string, error) {
	parts := strings.Fields(e.runtime.RunCommand)
	parts = append(parts, args...)
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)

	output, err := cmd.CombinedOutput()
	return string(output), err
}

// Test runs tests
func (e *Executor) Test(ctx context.Context) (string, error) {
	if e.runtime.TestCommand == "" {
		return "No test command configured", nil
	}

	parts := strings.Fields(e.runtime.TestCommand)
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)

	output, err := cmd.CombinedOutput()
	return string(output), err
}

// Execute runs an arbitrary command in the runtime
func (e *Executor) Execute(ctx context.Context, command string) (string, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	output, err := cmd.CombinedOutput()
	return string(output), err
}
