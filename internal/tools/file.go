package tools

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mini_claude_code/internal/config"
	"mini_claude_code/internal/security"
)

// ReadFileTool reads file contents
type ReadFileTool struct{}

func (t *ReadFileTool) Name() string {
	return "read_file"
}

func (t *ReadFileTool) Description() string {
	return "Read a UTF-8 text file. Optionally slice by line range or clamp length."
}

func (t *ReadFileTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type": "string",
			},
			"start_line": map[string]interface{}{
				"type":    "integer",
				"minimum": 1,
			},
			"end_line": map[string]interface{}{
				"type":    "integer",
				"minimum": -1,
			},
			"max_chars": map[string]interface{}{
				"type":    "integer",
				"minimum": 1,
				"maximum": 200000,
			},
		},
		"required":             []string{"path"},
		"additionalProperties": false,
	}
}

func (t *ReadFileTool) Execute(cfg *config.Config, input map[string]interface{}) (string, error) {
	sandbox, _ := security.NewSandbox(cfg.WorkDir)
	path := strings.TrimSpace(input["path"].(string))
	filePath, err := sandbox.SafePath(path)
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")
	start, end := 0, len(lines)

	if v, ok := input["start_line"]; ok {
		start = maxInt(0, minInt(toInt(v)-1, len(lines)))
	}
	if v, ok := input["end_line"]; ok && toInt(v) >= 0 {
		end = maxInt(start, minInt(toInt(v), len(lines)))
	}

	result := strings.Join(lines[start:end], "\n")
	maxChars := MaxToolResultChars
	if v, ok := input["max_chars"]; ok {
		maxChars = minInt(toInt(v), MaxToolResultChars)
	}

	return clampText(result, maxChars), nil
}

// WriteFileTool writes or appends to files
type WriteFileTool struct{}

func (t *WriteFileTool) Name() string {
	return "write_file"
}

func (t *WriteFileTool) Description() string {
	return "Create or overwrite/append a UTF-8 text file. Use overwrite unless explicitly asked to append."
}

func (t *WriteFileTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type": "string",
			},
			"content": map[string]interface{}{
				"type": "string",
			},
			"mode": map[string]interface{}{
				"type":    "string",
				"enum":    []string{"overwrite", "append"},
				"default": "overwrite",
			},
		},
		"required":             []string{"path", "content"},
		"additionalProperties": false,
	}
}

func (t *WriteFileTool) Execute(cfg *config.Config, input map[string]interface{}) (string, error) {
	sandbox, _ := security.NewSandbox(cfg.WorkDir)
	path := input["path"].(string)
	filePath, err := sandbox.SafePath(path)
	if err != nil {
		return "", err
	}

	content := input["content"].(string)
	mode := strings.ToLower(getString(input, "mode"))

	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return "", err
	}

	switch mode {
	case "append":
		if err := appendFile(filePath, content); err != nil {
			return "", err
		}
	default:
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			return "", err
		}
	}

	rel, err := filepath.Rel(cfg.WorkDir, filePath)
	if err != nil {
		rel = filePath
	}
	return fmt.Sprintf("wrote %d bytes to %s", len(content), rel), nil
}

// EditTextTool performs text edits
type EditTextTool struct{}

func (t *EditTextTool) Name() string {
	return "edit_text"
}

func (t *EditTextTool) Description() string {
	return "Small, precise text edits. Choose one action: replace | insert | delete_range."
}

func (t *EditTextTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type": "string",
			},
			"action": map[string]interface{}{
				"type": "string",
				"enum": []string{"replace", "insert", "delete_range"},
			},
			"find": map[string]interface{}{
				"type": "string",
			},
			"replace": map[string]interface{}{
				"type": "string",
			},
			"insert_after": map[string]interface{}{
				"type":    "integer",
				"minimum": -1,
			},
			"new_text": map[string]interface{}{
				"type": "string",
			},
			"range": map[string]interface{}{
				"type":     "array",
				"items":    map[string]interface{}{"type": "integer"},
				"minItems": 2,
				"maxItems": 2,
			},
		},
		"required":             []string{"path", "action"},
		"additionalProperties": false,
	}
}

func (t *EditTextTool) Execute(cfg *config.Config, input map[string]interface{}) (string, error) {
	sandbox, _ := security.NewSandbox(cfg.WorkDir)
	path := getString(input, "path")
	absPath, err := sandbox.SafePath(path)
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	text := string(data)

	action := strings.ToLower(getString(input, "action"))
	switch action {
	case "replace":
		return t.doReplace(absPath, text, input)
	case "insert":
		return t.doInsert(absPath, text, input)
	case "delete_range":
		return t.doDeleteRange(absPath, text, input)
	default:
		return "", fmt.Errorf("unsupported edit_text.action: %s", action)
	}
}

func (t *EditTextTool) doReplace(path, text string, input map[string]interface{}) (string, error) {
	findStr := getString(input, "find")
	if findStr == "" {
		return "", errors.New("edit_text.replace missing find")
	}
	replaceStr := getString(input, "replace")

	if !strings.Contains(text, findStr) {
		return "", errors.New("find string not found in file")
	}

	updated := strings.ReplaceAll(text, findStr, replaceStr)
	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return fmt.Sprintf("replace done (%d bytes)", len(updated)), nil
}

func (t *EditTextTool) doInsert(path, text string, input map[string]interface{}) (string, error) {
	lines := strings.Split(text, "\n")
	insertAfter := getIntOrDefault(input, "insert_after", -1)
	newText := getString(input, "new_text")

	if newText == "" {
		return "", errors.New("edit_text.insert missing new_text")
	}

	idx := insertAfter
	if idx < -1 {
		idx = -1
	}
	if idx >= len(lines) {
		idx = len(lines) - 1
	}

	result := make([]string, 0, len(lines)+1)
	if idx >= 0 {
		result = append(result, lines[:idx+1]...)
		newLines := strings.Split(newText, "\n")
		result = append(result, newLines...)
		result = append(result, lines[idx+1:]...)
	} else {
		newLines := strings.Split(newText, "\n")
		result = append(result, newLines...)
		result = append(result, lines...)
	}

	updated := strings.Join(result, "\n")
	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return fmt.Sprintf("insert done (%d bytes)", len(updated)), nil
}

func (t *EditTextTool) doDeleteRange(path, text string, input map[string]interface{}) (string, error) {
	rngRaw, ok := input["range"].([]interface{})
	if !ok || len(rngRaw) != 2 {
		return "", errors.New("edit_text.delete_range missing range")
	}
	start := toInt(rngRaw[0])
	end := toInt(rngRaw[1])

	if start < 0 || end < 0 {
		return "", errors.New("start and end must be non-negative")
	}
	if start > end {
		return "", errors.New("start must be <= end")
	}

	runes := []rune(text)
	if start >= len(runes) {
		return "", fmt.Errorf("start position %d out of bounds (file length: %d)", start, len(runes))
	}
	if end >= len(runes) {
		end = len(runes) - 1
	}

	result := append(runes[:start], runes[end+1:]...)
	updated := string(result)

	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return fmt.Sprintf("delete_range done (%d bytes)", len(updated)), nil
}

func appendFile(path, content string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return err
}

// Helper functions
func getString(input map[string]interface{}, key string) string {
	if v, ok := input[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getIntOrDefault(input map[string]interface{}, key string, def int) int {
	if v, ok := input[key]; ok {
		return toInt(v)
	}
	return def
}

func toInt(v interface{}) int {
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	case string:
		// Try parsing string as int
		var i int
		if _, err := fmt.Sscanf(val, "%d", &i); err == nil {
			return i
		}
	}
	return 0
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
