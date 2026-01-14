package security

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrPathRequired is returned when an empty path is provided
	ErrPathRequired = errors.New("path required")
	// ErrPathEscapesWorkspace is returned when a path escapes the workspace
	ErrPathEscapesWorkspace = errors.New("path escapes workspace")
)

// Sandbox provides security boundaries for file and command operations
type Sandbox struct {
	workDir string
}

// NewSandbox creates a new sandbox with the given working directory
func NewSandbox(workDir string) (*Sandbox, error) {
	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return nil, err
	}
	return &Sandbox{workDir: absWorkDir}, nil
}

// SafePath validates and returns the absolute path within the workspace
func (s *Sandbox) SafePath(p string) (string, error) {
	candidate := strings.TrimSpace(p)
	if candidate == "" {
		return "", ErrPathRequired
	}

	var joined string
	if filepath.IsAbs(candidate) {
		joined = filepath.Clean(candidate)
	} else {
		joined = filepath.Join(s.workDir, candidate)
	}

	abs, err := filepath.Abs(joined)
	if err != nil {
		return "", err
	}

	// Ensure the path is within the workspace
	if !strings.HasPrefix(abs, s.workDir+string(os.PathSeparator)) && abs != s.workDir {
		return "", ErrPathEscapesWorkspace
	}

	return abs, nil
}

// WorkDir returns the absolute path of the workspace
func (s *Sandbox) WorkDir() string {
	return s.workDir
}

// DangerLevel represents the danger level of a command
type DangerLevel int

const (
	// DangerLevelSafe means the command is safe to execute
	DangerLevelSafe DangerLevel = iota
	// DangerLevelSuspicious means the command should be flagged
	DangerLevelSuspicious
	// DangerLevelBlocked means the command should be blocked
	DangerLevelBlocked
)

// CommandChecker validates shell commands for security risks
type CommandChecker struct {
	blockedPatterns    []string
	suspiciousPatterns []string
}

// NewCommandChecker creates a new command security checker
func NewCommandChecker() *CommandChecker {
	return &CommandChecker{
		blockedPatterns: []string{
			"rm -rf /",
			"rm -rf /*",
			"shutdown",
			"reboot",
			"halt",
			":(){:|:&};:", // fork bomb
			"mkfs",
			"format",
		},
		suspiciousPatterns: []string{
			"sudo ",
			"su ",
			"chmod 777",
			"chown",
			"dd if",
			"> /dev/",
		},
	}
}

// CheckCommand evaluates the danger level of a command
func (c *CommandChecker) CheckCommand(cmd string) DangerLevel {
	lowered := strings.ToLower(strings.TrimSpace(cmd))

	// Check for blocked patterns
	for _, pattern := range c.blockedPatterns {
		if strings.Contains(lowered, pattern) {
			return DangerLevelBlocked
		}
	}

	// Check for suspicious patterns
	for _, pattern := range c.suspiciousPatterns {
		if strings.Contains(lowered, pattern) {
			return DangerLevelSuspicious
		}
	}

	return DangerLevelSafe
}

// IsDangerousCommand returns true if the command should be blocked
func (c *CommandChecker) IsDangerousCommand(cmd string) bool {
	return c.CheckCommand(cmd) == DangerLevelBlocked
}
