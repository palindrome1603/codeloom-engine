package tool

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

//go:embed prompts/bash.txt
var bashDescription string

const (
	defaultBashTimeout = 30 * time.Second
	maxOutputSize      = 100 * 1024 // 100KB
)

// BashTool implements shell command execution
type BashTool struct {
	BaseTool
}

// NewBashTool creates a new bash tool
func NewBashTool() Tool {
	return &BashTool{
		BaseTool: BaseTool{
			id:          "bash",
			description: bashDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "The shell command to execute",
					},
					"workingDirectory": map[string]any{
						"type":        "string",
						"description": "The working directory for the command",
					},
					"background": map[string]any{
						"type":        "boolean",
						"description": "Run command in background (for servers, long-running processes). Returns immediately with process info.",
					},
					"timeout": map[string]any{
						"type":        "number",
						"description": "Timeout in seconds (default: 30). Only applies to foreground commands.",
					},
				},
				"required": []string{"command"},
			},
			execute: executeBash,
		},
	}
}

// executeBackgroundBash runs a command in the background and returns immediately
func executeBackgroundBash(command, workingDir string) (*Result, error) {
	// Generate unique log file name
	timestamp := time.Now().Unix()
	logFile := fmt.Sprintf("/tmp/codeloom_bg_%d.log", timestamp)

	// Use nohup and redirect output to prevent process from dying
	// Wrap command to make it truly detached from parent process
	wrappedCommand := fmt.Sprintf("nohup sh -c '%s' > %s 2>&1 & echo $!",
		strings.ReplaceAll(command, "'", "'\\''"), logFile)

	cmd := exec.Command("sh", "-c", wrappedCommand)
	cmd.Dir = workingDir

	// Set process attributes to detach from parent
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true, // Create new process group
	}

	startTime := time.Now()
	output, err := cmd.CombinedOutput()
	duration := time.Since(startTime)

	if err != nil {
		return nil, fmt.Errorf("failed to start background process: %w\nOutput: %s", err, string(output))
	}

	// Parse PID from output
	pidStr := strings.TrimSpace(string(output))
	pid := 0
	fmt.Sscanf(pidStr, "%d", &pid)

	// Wait a moment and verify process is running
	time.Sleep(500 * time.Millisecond)
	checkCmd := exec.Command("ps", "-p", fmt.Sprintf("%d", pid))
	checkErr := checkCmd.Run()

	processStatus := "✅ Running"
	if checkErr != nil {
		processStatus = "⚠️  Process may have exited (check logs)"
	}

	// Format output
	var resultOutput strings.Builder
	resultOutput.WriteString("Background Process Started\n")
	fmt.Fprintf(&resultOutput, "Command: %s\n", command)
	fmt.Fprintf(&resultOutput, "Working Directory: %s\n", workingDir)
	fmt.Fprintf(&resultOutput, "PID: %d\n", pid)
	fmt.Fprintf(&resultOutput, "Status: %s\n", processStatus)
	fmt.Fprintf(&resultOutput, "Started in: %v\n\n", duration)
	fmt.Fprintf(&resultOutput, "📝 Logs: %s\n", logFile)
	fmt.Fprintf(&resultOutput, "🔍 Check status: ps -p %d\n", pid)
	fmt.Fprintf(&resultOutput, "📋 View logs: tail -f %s\n", logFile)
	fmt.Fprintf(&resultOutput, "🛑 Stop process: kill %d\n", pid)

	return &Result{
		Title:  "bash (background)",
		Output: resultOutput.String(),
		Metadata: map[string]any{
			"command":    command,
			"pid":        pid,
			"background": true,
			"duration":   duration.String(),
			"log_file":   logFile,
		},
	}, nil
}

func executeBash(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	command, ok := args["command"].(string)
	if !ok {
		return nil, fmt.Errorf("command is required")
	}

	workingDir := "."
	if dir, ok := args["workingDirectory"].(string); ok {
		workingDir = dir
	}

	background := false
	if bg, ok := args["background"].(bool); ok {
		background = bg
	}

	timeout := defaultBashTimeout
	if t, ok := args["timeout"].(float64); ok {
		timeout = time.Duration(t) * time.Second
	}

	// Check permissions (simplified - would need more sophisticated checking)
	if err := toolCtx.Ask("bash", command); err != nil {
		return nil, fmt.Errorf("permission denied: %w", err)
	}

	// Handle background processes differently
	if background {
		return executeBackgroundBash(command, workingDir)
	}

	// Create command with timeout
	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, "sh", "-c", command)
	cmd.Dir = workingDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Execute
	startTime := time.Now()
	err := cmd.Run()
	duration := time.Since(startTime)

	// Collect output
	stdoutStr := stdout.String()
	stderrStr := stderr.String()

	// Truncate if too large
	truncated := false
	if len(stdoutStr) > maxOutputSize {
		stdoutStr = stdoutStr[:maxOutputSize] + "\n... (output truncated)"
		truncated = true
	}
	if len(stderrStr) > maxOutputSize {
		stderrStr = stderrStr[:maxOutputSize] + "\n... (output truncated)"
		truncated = true
	}

	// Format output
	var output strings.Builder
	output.WriteString(fmt.Sprintf("Command: %s\n", command))
	output.WriteString(fmt.Sprintf("Working Directory: %s\n", workingDir))
	output.WriteString(fmt.Sprintf("Duration: %v\n\n", duration))

	if stdoutStr != "" {
		output.WriteString("STDOUT:\n")
		output.WriteString(stdoutStr)
		output.WriteString("\n\n")
	}

	if stderrStr != "" {
		output.WriteString("STDERR:\n")
		output.WriteString(stderrStr)
		output.WriteString("\n\n")
	}

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, fmt.Errorf("command execution failed: %w", err)
		}
	}

	output.WriteString(fmt.Sprintf("Exit Code: %d", exitCode))

	title := "bash"
	if exitCode != 0 {
		title = fmt.Sprintf("bash (exit %d)", exitCode)
	}

	return &Result{
		Title:  title,
		Output: output.String(),
		Metadata: map[string]any{
			"command":   command,
			"exitCode":  exitCode,
			"duration":  duration.String(),
			"truncated": truncated,
		},
	}, nil
}
