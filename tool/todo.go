package tool

import (
	"context"
	"fmt"
	"time"
)

const todoDescription = `Manage a todo list for tracking tasks and progress.

This tool helps track work items, priorities, and completion status.

Parameters:
- action: Operation to perform (add, list, complete, delete)
- task: Task description (for add action)
- id: Task ID (for complete/delete actions)
- priority: Priority level (high, medium, low)

Returns the updated todo list.`

type TodoTool struct {
	BaseTool
	todos map[int]*TodoItem
	nextID int
}

type TodoItem struct {
	ID          int       `json:"id"`
	Task        string    `json:"task"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func NewTodoTool() Tool {
	return &TodoTool{
		BaseTool: BaseTool{
			id:          "todo",
			description: todoDescription,
			parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"action": map[string]any{
						"type":        "string",
						"description": "Action to perform",
						"enum":        []string{"add", "list", "complete", "delete", "clear"},
					},
					"task": map[string]any{
						"type":        "string",
						"description": "Task description",
					},
					"id": map[string]any{
						"type":        "integer",
						"description": "Task ID",
					},
					"priority": map[string]any{
						"type":        "string",
						"description": "Priority (high, medium, low)",
						"enum":        []string{"high", "medium", "low"},
						"default":     "medium",
					},
				},
				"required": []string{"action"},
			},
		},
		todos:  make(map[int]*TodoItem),
		nextID: 1,
	}
}

func (t *TodoTool) Execute(ctx context.Context, args map[string]any, toolCtx *Context) (*Result, error) {
	action := args["action"].(string)

	switch action {
	case "add":
		return t.addTodo(args)
	case "list":
		return t.listTodos()
	case "complete":
		return t.completeTodo(args)
	case "delete":
		return t.deleteTodo(args)
	case "clear":
		return t.clearTodos()
	default:
		return nil, fmt.Errorf("unknown action: %s", action)
	}
}

func (t *TodoTool) addTodo(args map[string]any) (*Result, error) {
	task, ok := args["task"].(string)
	if !ok || task == "" {
		return nil, fmt.Errorf("task description required")
	}

	priority := "medium"
	if p, ok := args["priority"].(string); ok {
		priority = p
	}

	todo := &TodoItem{
		ID:        t.nextID,
		Task:      task,
		Priority:  priority,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	t.todos[t.nextID] = todo
	t.nextID++

	output := fmt.Sprintf("✅ Added task #%d: %s (Priority: %s)\n", todo.ID, todo.Task, todo.Priority)
	output += t.formatTodoList()

	return &Result{
		Title:  "Todo added",
		Output: output,
		Metadata: map[string]any{
			"todo":  todo,
			"total": len(t.todos),
		},
	}, nil
}

func (t *TodoTool) listTodos() (*Result, error) {
	output := t.formatTodoList()
	
	return &Result{
		Title:  "Todo list",
		Output: output,
		Metadata: map[string]any{
			"todos": t.todos,
			"total": len(t.todos),
		},
	}, nil
}

func (t *TodoTool) completeTodo(args map[string]any) (*Result, error) {
	id, ok := args["id"].(float64)
	if !ok {
		return nil, fmt.Errorf("task ID required")
	}

	taskID := int(id)
	todo, exists := t.todos[taskID]
	if !exists {
		return nil, fmt.Errorf("task #%d not found", taskID)
	}

	now := time.Now()
	todo.Status = "completed"
	todo.CompletedAt = &now

	output := fmt.Sprintf("✅ Completed task #%d: %s\n", todo.ID, todo.Task)
	output += t.formatTodoList()

	return &Result{
		Title:  "Todo completed",
		Output: output,
		Metadata: map[string]any{
			"todo": todo,
		},
	}, nil
}

func (t *TodoTool) deleteTodo(args map[string]any) (*Result, error) {
	id, ok := args["id"].(float64)
	if !ok {
		return nil, fmt.Errorf("task ID required")
	}

	taskID := int(id)
	todo, exists := t.todos[taskID]
	if !exists {
		return nil, fmt.Errorf("task #%d not found", taskID)
	}

	delete(t.todos, taskID)

	output := fmt.Sprintf("🗑️  Deleted task #%d: %s\n", taskID, todo.Task)
	output += t.formatTodoList()

	return &Result{
		Title:  "Todo deleted",
		Output: output,
	}, nil
}

func (t *TodoTool) clearTodos() (*Result, error) {
	count := len(t.todos)
	t.todos = make(map[int]*TodoItem)

	return &Result{
		Title:  "Todos cleared",
		Output: fmt.Sprintf("🗑️  Cleared %d todo(s)", count),
	}, nil
}

func (t *TodoTool) formatTodoList() string {
	if len(t.todos) == 0 {
		return "No todos yet. Add some tasks to get started!\n"
	}

	pending := 0
	completed := 0
	
	output := fmt.Sprintf("\n📋 Todo List (%d total):\n\n", len(t.todos))
	
	for id := 1; id < t.nextID; id++ {
		todo, exists := t.todos[id]
		if !exists {
			continue
		}

		status := "⬜"
		if todo.Status == "completed" {
			status = "✅"
			completed++
		} else {
			pending++
		}

		priority := ""
		switch todo.Priority {
		case "high":
			priority = "🔴"
		case "medium":
			priority = "🟡"
		case "low":
			priority = "🟢"
		}

		output += fmt.Sprintf("%s #%d %s %s\n", status, todo.ID, priority, todo.Task)
	}

	output += fmt.Sprintf("\n📊 Progress: %d completed, %d pending\n", completed, pending)
	
	return output
}
