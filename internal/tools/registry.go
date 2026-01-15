package tools

import (
	"encoding/json"
	"fmt"
	"strings"

	"mini_claude_code/internal/config"
	"mini_claude_code/internal/models"
)

const (
	// MaxToolResultChars is the maximum length of tool output
	MaxToolResultChars = 100000
	// MaxTodoItems is the maximum number of todo items allowed
	MaxTodoItems = 20
)

// Tool represents a callable tool
type Tool interface {
	// Name returns the tool name
	Name() string
	// Description returns the tool description
	Description() string
	// Parameters returns the JSON schema for parameters
	Parameters() map[string]interface{}
	// Execute runs the tool with the given input
	Execute(cfg *config.Config, input map[string]interface{}) (string, error)
}

// Registry manages tool registration and execution
type Registry struct {
	tools   map[string]Tool
	todoMgr *TodoManager
}

// NewRegistry creates a new tool registry
func NewRegistry(todoMgr *TodoManager) *Registry {
	r := &Registry{
		tools:   make(map[string]Tool),
		todoMgr: todoMgr,
	}
	// Register built-in tools
	r.Register(&BashTool{})
	r.Register(&ReadFileTool{})
	r.Register(&WriteFileTool{})
	r.Register(&EditTextTool{})
	r.Register(NewTodoWriteTool(todoMgr))
	return r
}

// Register adds a tool to the registry
func (r *Registry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

// Get returns a tool by name
func (r *Registry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// Execute runs a tool by name
func (r *Registry) Execute(name string, cfg *config.Config, input map[string]interface{}) (string, error) {
	tool, ok := r.Get(name)
	if !ok {
		return "", fmt.Errorf("unknown tool: %s", name)
	}
	return tool.Execute(cfg, input)
}

// Definitions returns the tool definitions for the API
func (r *Registry) Definitions() []map[string]interface{} {
	defs := make([]map[string]interface{}, 0, len(r.tools))
	for _, tool := range r.tools {
		defs = append(defs, map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        tool.Name(),
				"description": tool.Description(),
				"parameters":  tool.Parameters(),
			},
		})
	}
	return defs
}

// ExecuteToolCall executes a tool call and returns a result message
func ExecuteToolCall(registry *Registry, cfg *config.Config, tc models.ToolCall) models.Message {
	// Parse the JSON arguments string
	var args map[string]interface{}
	if tc.Function.Arguments != "" {
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
			result := fmt.Sprintf("failed to parse tool arguments: %v", err)
			return models.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Name:       tc.Function.Name,
				Content:    result,
			}
		}
	}

	result, err := registry.Execute(tc.Function.Name, cfg, args)
	if err != nil {
		result = err.Error()
	}
	return models.Message{
		Role:       "tool",
		ToolCallID: tc.ID,
		Name:       tc.Function.Name,
		Content:    clampText(result, MaxToolResultChars),
	}
}

func clampText(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= limit {
		return s
	}

	truncated := strings.Join(lines[:limit], "\n")
	extras := len(lines) - limit
	return fmt.Sprintf("%s\n\n...<truncated %d chars>", truncated, extras)
}
