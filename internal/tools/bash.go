package tools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"mini_claude_code/internal/config"
	"mini_claude_code/internal/security"
)

// BashTool executes shell commands
type BashTool struct{}

func (t *BashTool) Name() string {
	return "bash"
}

func (t *BashTool) Description() string {
	return "Execute a shell command inside the project workspace. Use for scaffolding, formatting, running scripts, etc."
}

func (t *BashTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"command": map[string]interface{}{
				"type":        "string",
				"description": "Shell command to run",
			},
			"timeout_ms": map[string]interface{}{
				"type":    "integer",
				"minimum": 1000,
				"maximum": 120000,
			},
		},
		"required":             []string{"command"},
		"additionalProperties": false,
	}
}

func (t *BashTool) Execute(cfg *config.Config, input map[string]interface{}) (string, error) {
	rawCmd, ok := input["command"]
	if !ok || rawCmd == nil {
		return "", errors.New("missing bash.command")
	}
	command, ok := rawCmd.(string)
	if !ok {
		return "", errors.New("bash.command must be a string")
	}
	command = strings.TrimSpace(command)
	if command == "" {
		return "", errors.New("bash.command cannot be empty")
	}

	// Security check
	checker := security.NewCommandChecker()
	if checker.IsDangerousCommand(command) {
		return "", errors.New("blocked dangerous command")
	}

	timeout := 30000
	if v, ok := input["timeout_ms"]; ok {
		switch val := v.(type) {
		case float64:
			timeout = int(val)
		case int:
			timeout = val
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Millisecond)
	defer cancel()

	// Platform-specific shell selection
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", command)
	} else {
		cmd = exec.CommandContext(ctx, "bash", "-lc", command)
	}
	cmd.Dir = cfg.WorkDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "(timeout)", nil
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			output := strings.TrimSpace(strings.Join(
				[]string{stdout.String(), stderr.String()},
				" \n",
			))
			if output == "" {
				output = "(no output)"
			}
			return fmt.Sprintf("%s\n(exit error: %v)", output, err), nil
		}
		return "", err
	}

	output := strings.TrimSpace(strings.Join(
		[]string{stdout.String(), stderr.String()},
		" \n",
	))
	if output == "" {
		return "(no output)", nil
	}
	return clampText(output, MaxToolResultChars), nil
}
