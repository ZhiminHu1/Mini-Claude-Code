package tools

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"mini_claude_code/internal/config"
)

// TodoManager manages the todo list (thread-safe)
type TodoManager struct {
	items []TodoItem
	mu    sync.Mutex
}

// TodoItem represents a single todo task
type TodoItem struct {
	ID         string `json:"id"`
	Content    string `json:"content"`
	Status     string `json:"status"` // pending|in_progress|completed
	ActiveForm string `json:"active_form"`
}

// Update replaces the todo list with new items (thread-safe)
func (tm *TodoManager) Update(items []TodoItem) (string, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if len(items) > MaxTodoItems {
		return "", fmt.Errorf("todo list is limited to %d items", MaxTodoItems)
	}

	// Validate items
	seenIDs := make(map[string]bool)
	inProgressCount := 0

	for _, item := range items {
		// Check duplicate IDs
		if seenIDs[item.ID] {
			return "", fmt.Errorf("duplicate todo id: %s", item.ID)
		}
		seenIDs[item.ID] = true

		// Check content
		if strings.TrimSpace(item.Content) == "" {
			return "", errors.New("todo content cannot be empty")
		}

		// Check activeForm
		if strings.TrimSpace(item.ActiveForm) == "" {
			return "", errors.New("todo activeForm cannot be empty")
		}

		// Check status
		status := strings.ToLower(item.Status)
		if status != "pending" && status != "in_progress" && status != "completed" {
			return "", errors.New("status must be one of: pending, in_progress, completed")
		}
		item.Status = status

		if status == "in_progress" {
			inProgressCount++
		}
	}

	if inProgressCount > 1 {
		return "", errors.New("only one task can be in_progress at a time")
	}

	tm.items = items
	return tm.render(), nil
}

// Render returns the formatted todo list (thread-safe)
func (tm *TodoManager) Render() string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.render()
}

// Stats returns todo statistics (thread-safe)
func (tm *TodoManager) Stats() map[string]int {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	completed := 0
	inProgress := 0
	for _, todo := range tm.items {
		if todo.Status == "completed" {
			completed++
		} else if todo.Status == "in_progress" {
			inProgress++
		}
	}

	return map[string]int{
		"total":       len(tm.items),
		"completed":   completed,
		"in_progress": inProgress,
	}
}

func (tm *TodoManager) render() string {
	const (
		todoPendingColor   = "\x1b[38;2;176;176;176m"
		todoProgressColor  = "\x1b[38;2;120;200;255m"
		todoCompletedColor = "\x1b[38;2;34;139;34m"
		strikethrough      = "\x1b[9m"
		reset              = "\x1b[0m"
	)

	if len(tm.items) == 0 {
		return fmt.Sprintf("%s☐ No todos yet%s", todoPendingColor, reset)
	}

	var lines []string
	for _, todo := range tm.items {
		mark := "☐"
		if todo.Status == "completed" {
			mark = "☒"
		}

		var line string
		switch todo.Status {
		case "completed":
			line = fmt.Sprintf("%s%s%s %s%s", todoCompletedColor, strikethrough, mark, todo.Content, reset)
		case "in_progress":
			line = fmt.Sprintf("%s%s %s%s", todoProgressColor, mark, todo.Content, reset)
		default:
			line = fmt.Sprintf("%s%s %s%s", todoPendingColor, mark, todo.Content, reset)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// TodoWriteTool updates the todo list
type TodoWriteTool struct {
	manager *TodoManager
}

func NewTodoWriteTool(manager *TodoManager) *TodoWriteTool {
	return &TodoWriteTool{manager: manager}
}

func (t *TodoWriteTool) Name() string {
	return "TodoWrite"
}

func (t *TodoWriteTool) Description() string {
	return "Update the shared todo list (pending | in_progress | completed)."
}

func (t *TodoWriteTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"items": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{"type": "string"},
						"content": map[string]interface{}{
							"type": "string",
						},
						"activeForm": map[string]interface{}{
							"type": "string",
						},
						"status": map[string]interface{}{
							"type": "string",
							"enum": []string{"pending", "in_progress", "completed"},
						},
					},
					"required":             []string{"content", "activeForm", "status"},
					"additionalProperties": false,
				},
				"maxItems": MaxTodoItems,
			},
		},
		"required":             []string{"items"},
		"additionalProperties": false,
	}
}

func (t *TodoWriteTool) Execute(cfg *config.Config, input map[string]interface{}) (string, error) {
	itemsRaw, ok := input["items"]
	if !ok {
		return "", errors.New("todo_update.items missing items")
	}

	itemList, ok := itemsRaw.([]interface{})
	if !ok {
		return "", errors.New("todo_update.items items is not an array")
	}

	items := make([]TodoItem, 0, len(itemList))
	for i, rawItem := range itemList {
		rawItemMap, ok := rawItem.(map[string]interface{})
		if !ok {
			return "", fmt.Errorf("todo_update.items items %d is not a object", i)
		}

		id := getString(rawItemMap, "id")
		if id == "" {
			id = fmt.Sprintf("%d", i+1)
		}

		content := getString(rawItemMap, "content")
		activeForm := getString(rawItemMap, "activeForm")
		status := getString(rawItemMap, "status")
		if status == "" {
			status = "pending"
		}

		items = append(items, TodoItem{
			ID:         id,
			Content:    content,
			Status:     status,
			ActiveForm: activeForm,
		})
	}

	boardView, err := t.manager.Update(items)
	if err != nil {
		return "", err
	}

	stats := t.manager.Stats()
	var summary string
	if stats["total"] == 0 {
		summary = "No todos have been created"
	} else {
		summary = fmt.Sprintf("Status updated: %d completed, %d in progress.",
			stats["completed"], stats["in_progress"])
	}

	if summary != "" {
		return boardView + "\n\n" + summary, nil
	}
	return boardView, nil
}
