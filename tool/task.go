package tool

import (
	"context"
	"fmt"
	"sync"
)

const taskDescription = `Delegate work to sub-tasks or parallel operations.

This tool allows breaking down complex operations into smaller tasks that can run in parallel.

Parameters:
- tasks: Array of task objects, each with:
  - name: Task name/description
  - operation: Tool to execute
  - args: Arguments for the tool

Returns results from all tasks.`

type TaskTool struct {
	BaseTool
	mu sync.Mutex
}

type TaskDefinition struct {
	Name      string         `json:"name"`
	Operation string         `json:"operation"`
	Args      map[string]any `json:"args"`
}

type TaskResult struct {
	Name    string `json:"name"`
	Success bool   `json:"success"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
}

func NewTaskTool() Tool {
	return &TaskTool{
		BaseTool: BaseTool{
			id:          "task",
			description: taskDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tasks": map[string]any{
						"type": "array",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"name": map[string]any{
									"type":        "string",
									"description": "Task name",
								},
								"operation": map[string]any{
									"type":        "string",
									"description": "Tool to execute",
								},
								"args": map[string]any{
									"type":        "object",
									"description": "Tool arguments",
								},
							},
							"required": []string{"name", "operation", "args"},
						},
					},
					"parallel": map[string]any{
						"type":        "boolean",
						"description": "Run tasks in parallel",
						"default":     false,
					},
				},
				"required": []string{"tasks"},
			},
		},
	}
}

func (t *TaskTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	tasksRaw := args["tasks"].([]any)
	parallel := false
	if p, ok := args["parallel"].(bool); ok {
		parallel = p
	}

	var tasks []TaskDefinition
	for _, taskRaw := range tasksRaw {
		taskMap := taskRaw.(map[string]any)
		tasks = append(tasks, TaskDefinition{
			Name:      taskMap["name"].(string),
			Operation: taskMap["operation"].(string),
			Args:      taskMap["args"].(map[string]any),
		})
	}

	var results []TaskResult
	if parallel {
		results = t.executeParallel(ctx, tasks, toolCtx)
	} else {
		results = t.executeSequential(ctx, tasks, toolCtx)
	}

	output := fmt.Sprintf("Executed %d task(s):\n\n", len(results))
	for i, result := range results {
		status := "✅"
		if !result.Success {
			status = "❌"
		}
		output += fmt.Sprintf("%d. %s %s\n", i+1, status, result.Name)
		if result.Error != "" {
			output += fmt.Sprintf("   Error: %s\n", result.Error)
		}
	}

	return &Result{
		Title:  "Task execution complete",
		Output: output,
		Metadata: map[string]any{
			"results": results,
			"total":   len(results),
		},
	}, nil
}

func (t *TaskTool) executeSequential(ctx context.Context, tasks []TaskDefinition, toolCtx *Context) []TaskResult {
	var results []TaskResult
	allTools := []Tool{
		NewBashTool(),
		NewReadTool(),
		NewEditTool(),
		NewGrepTool(),
		NewGlobTool(),
		NewWriteTool(),
		NewPatchTool(),
		NewMultiEditTool(),
		NewWebSearchTool(),
		NewWebFetchTool(),
		NewCodeSearchTool(),
	}

	for _, task := range tasks {
		result := TaskResult{
			Name:    task.Name,
			Success: false,
		}

		// Find the tool
		var tool Tool
		for _, t := range allTools {
			if t.ID() == task.Operation {
				tool = t
				break
			}
		}

		if tool == nil {
			result.Error = fmt.Sprintf("tool not found: %s", task.Operation)
			results = append(results, result)
			continue
		}

		// Execute the tool
		res, err := tool.Execute(ctx, task.Args, toolCtx)
		if err != nil {
			result.Error = err.Error()
		} else {
			result.Success = true
			result.Output = res.Output
		}

		results = append(results, result)
	}

	return results
}

func (t *TaskTool) executeParallel(ctx context.Context, tasks []TaskDefinition, toolCtx *Context) []TaskResult {
	results := make([]TaskResult, len(tasks))
	var wg sync.WaitGroup
	allTools := []Tool{
		NewBashTool(),
		NewReadTool(),
		NewEditTool(),
		NewGrepTool(),
		NewGlobTool(),
		NewWriteTool(),
		NewPatchTool(),
		NewMultiEditTool(),
		NewWebSearchTool(),
		NewWebFetchTool(),
		NewCodeSearchTool(),
	}

	for i, task := range tasks {
		wg.Add(1)
		go func(idx int, tsk TaskDefinition) {
			defer wg.Done()

			result := TaskResult{
				Name:    tsk.Name,
				Success: false,
			}

			// Find the tool
			var tool Tool
			for _, t := range allTools {
				if t.ID() == tsk.Operation {
					tool = t
					break
				}
			}

			if tool == nil {
				result.Error = fmt.Sprintf("tool not found: %s", tsk.Operation)
				results[idx] = result
				return
			}

			// Execute the tool
			res, err := tool.Execute(ctx, tsk.Args, toolCtx)
			if err != nil {
				result.Error = err.Error()
			} else {
				result.Success = true
				result.Output = res.Output
			}

			results[idx] = result
		}(i, task)
	}

	wg.Wait()
	return results
}
