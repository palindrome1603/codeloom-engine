package container

// ContainerConfig holds container configuration
type ContainerConfig struct {
	Name       string
	Image      string
	Command    []string
	WorkingDir string
	Env        []string
	Volumes    []string
	Memory     int64 // bytes
	CPUQuota   int64 // nano CPUs
}

// DefaultConfig returns default container configuration
func DefaultConfig() *ContainerConfig {
	return &ContainerConfig{
		Image:      "ubuntu:24.04",
		WorkingDir: "/workspace",
		Memory:     512 * 1024 * 1024,  // 512MB
		CPUQuota:   1000000000,         // 1 CPU
	}
}

// WithImage sets the container image
func (c *ContainerConfig) WithImage(image string) *ContainerConfig {
	c.Image = image
	return c
}

// WithCommand sets the container command
func (c *ContainerConfig) WithCommand(cmd []string) *ContainerConfig {
	c.Command = cmd
	return c
}

// WithEnv adds environment variables
func (c *ContainerConfig) WithEnv(env []string) *ContainerConfig {
	c.Env = append(c.Env, env...)
	return c
}

// WithVolume adds a volume mount
func (c *ContainerConfig) WithVolume(hostPath, containerPath string) *ContainerConfig {
	c.Volumes = append(c.Volumes, hostPath+":"+containerPath)
	return c
}

// WithMemory sets memory limit
func (c *ContainerConfig) WithMemory(bytes int64) *ContainerConfig {
	c.Memory = bytes
	return c
}

// WithCPU sets CPU quota
func (c *ContainerConfig) WithCPU(nanoCPUs int64) *ContainerConfig {
	c.CPUQuota = nanoCPUs
	return c
}
