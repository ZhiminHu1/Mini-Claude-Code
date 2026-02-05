package tools

import (
	"errors"
	"fmt"
	"mini_claude_code/internal/utils"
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
	return "Read the complete contents of a text file from the workspace. Returns the file content as plain text. Use this to examine source code, config files, and any text-based files. The file content includes all lines with their original line endings preserved."
}

func (t *ReadFileTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Absolute or relative path to the file to read",
			},
			"start_line": map[string]interface{}{
				"type": "integer",

				"minimum":     1,
				"description": "Optional: Starting line number (1-indexed, inclusive). If omitted, starts from line 1.",
			},
			"end_line": map[string]interface{}{
				"type":        "integer",
				"minimum":     -1,
				"description": "Optional: Ending line number (1-indexed, inclusive). Use -1 or omit to read to the end of file.",
			},
			"max_chars": map[string]interface{}{
				"type":        "integer",
				"minimum":     1,
				"maximum":     200000,
				"description": "Optional: Maximum characters to return. If the file exceeds this, it will be truncated with a notice. Default is 100000.",
			},
		},
		"required":             []string{"path"},
		"additionalProperties": false,
	}
}

func (t *ReadFileTool) Execute(cfg *config.Config, input map[string]interface{}) (string, error) {
	sandbox, err := security.NewSandbox(cfg.WorkDir)
	if err != nil {
		return "", err
	}
	path := getString(input, "path")
	abs, err := sandbox.SafePath(path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	text := string(data)
	lines := strings.Split(text, "\n")

	start := 0
	if val, ok := utils.GetOptionalInt(input, "start_line"); ok {
		if val < 1 {
			val = 1
		}
		start = val - 1
		if start > len(lines) {
			start = len(lines)
		}
	}
	end := len(lines)
	if val, ok := utils.GetOptionalInt(input, "end_line"); ok {
		if val >= 0 {
			if val < start {
				end = start
			} else if val > len(lines) {
				end = len(lines)
			} else {
				end = val
			}
		}
	}
	if start > end {
		start = end
	}
	if cfg.Debug {
		//fmt.Print(input)
	}
	sliced := strings.Join(lines[start:end], "\n")
	maxChars := getIntOrDefault(input, "max_chars", MaxToolResultChars)

	// Build result with metadata footer for better LLM understanding
	result := sliced
	linesReturned := end - start
	totalLines := len(lines)
	wasTruncated := false

	// Check if content would be truncated
	if len([]rune(sliced)) > maxChars {
		wasTruncated = true
		result = clampText(sliced, maxChars)
	}

	// Add metadata footer to help LLM understand the file structure
	metadata := fmt.Sprintf("\n\n[File metadata: %d total lines, returned lines %d-%d (%d lines), %d chars, truncated: %v]",
		totalLines, start+1, end, linesReturned, len([]rune(result)), wasTruncated)
	result += metadata

	return result, nil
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
				"type":        "integer",
				"minimum":     0,
				"description": "Line number AFTER which to insert (1-indexed). Use 0 to insert at the beginning, -1 to insert before all content.",
			},
			"new_text": map[string]interface{}{
				"type": "string",
			},
			"range": map[string]interface{}{
				"type":        "array",
				"items":       map[string]interface{}{"type": "integer"},
				"minItems":    2,
				"maxItems":    2,
				"description": "Line range to delete [start, end] (1-indexed, inclusive). Example: [17, 24] deletes lines 17 through 24.",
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
	lineCount := len(lines)
	insertAfter := getIntOrDefault(input, "insert_after", -1)
	newText := getString(input, "new_text")
	newLines := strings.Split(newText, "\n")
	if newText == "" || len(newLines) == 0 {
		return "", errors.New("edit_text.insert missing new_text")
	}

	// Convert 1-based line number to 0-based index
	// -1 = insert at beginning, 0 = insert at beginning, N = insert after line N
	var idx int
	if insertAfter == -1 {
		idx = -1 // Insert at beginning
	} else if insertAfter == 0 {
		idx = -1 // Insert at beginning (alternative)
	} else {
		// 1-based: insertAfter=1 means after line 1 (index 0)
		idx = insertAfter - 1
	}

	// Clamp to valid range
	if idx < -1 {
		idx = -1
	}
	if idx >= lineCount {
		idx = lineCount - 1
	}

	result := make([]string, 0, len(lines)+len(newLines))
	if idx >= 0 {
		result = append(result, lines[:idx+1]...)
		result = append(result, newLines...)
		result = append(result, lines[idx+1:]...)
	} else {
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
	// Input is 1-based line numbers
	startLine := toInt(rngRaw[0])
	endLine := toInt(rngRaw[1])

	if startLine < 1 || endLine < 1 {
		return "", errors.New("start and end must be 1-based line numbers (>= 1)")
	}
	if startLine > endLine {
		return "", errors.New("start must be <= end")
	}

	lines := strings.Split(text, "\n")
	lineCount := len(lines)

	// Handle empty file case
	if lineCount == 1 && lines[0] == "" {
		return "", errors.New("cannot delete from empty file")
	}

	// Validate bounds (1-based)
	if startLine > lineCount {
		return "", fmt.Errorf("start line %d out of bounds (file has %d lines)", startLine, lineCount)
	}
	// Allow endLine to equal lineCount (delete to end of file)
	if endLine > lineCount {
		return "", fmt.Errorf("end line %d out of bounds (file has %d lines)", endLine, lineCount)
	}

	// Convert 1-based to 0-based indices
	startIdx := startLine - 1
	endIdx := endLine - 1

	// Calculate bounds for deletion (inclusive range)
	// Keep lines [0:startIdx] and [endIdx+1:]
	linesRemoved := endIdx - startIdx + 1
	result := make([]string, 0, lineCount-linesRemoved)
	result = append(result, lines[:startIdx]...)
	result = append(result, lines[endIdx+1:]...)

	updated := strings.Join(result, "\n")

	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	return fmt.Sprintf("delete_range done (%d bytes, %d lines removed), please check result", len(updated), linesRemoved), nil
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
