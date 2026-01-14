# Mini Claude Code

A lightweight AI coding agent written in Go, inspired by Claude Code. It enables interactive AI-assisted programming with tool calling capabilities.

English | [简体中文](README.zh-CN.md)

## Features

- **Interactive REPL** - Chat with the AI agent in your terminal
- **Tool Calling** - AI can execute file operations and shell commands
- **Security Sandbox** - Path validation and command filtering for safe operations
- **Multi-platform** - Supports Windows (PowerShell) and Unix-like systems (Bash)
- **Streaming Support** - Optional streaming responses for real-time output
- **Todo Tracking** - Built-in task management for complex workflows

## Architecture

```
mini_claude_code/
├── main.go           # Entry point, REPL loop
├── internal/
│   ├── agent/        # Core agent logic and loop
│   ├── api/          # API client for LLM communication
│   ├── config/       # Configuration management
│   ├── models/       # Data models and types
│   ├── security/     # Sandbox and command validation
│   ├── tools/        # Tool implementations (bash, file operations)
│   └── ui/           # Terminal UI utilities
```

## Installation

### Prerequisites

- Go 1.25 or later
- An API key for a compatible LLM provider (e.g., GLM-4)

### Build from source

```bash
git clone https://github.com/YOUR_USERNAME/mini_claude_code.git
cd mini_claude_code
go build -o mcagent
```

## Configuration

Create a `.env` file in the project directory:

```env
API_KEY=your_api_key_here
BASE_URL=https://open.bigmodel.cn/api/paas/v4
MODEL=glm-4.7
MAX_TOKENS=65536
DEBUG=false
STREAM=false
THINKING=false
```

| Variable | Description | Default |
|----------|-------------|---------|
| `API_KEY` | Your API key | *required* |
| `BASE_URL` | API base URL | `https://open.bigmodel.cn/api/paas/v4` |
| `MODEL` | Model name | `glm-4.7` |
| `MAX_TOKENS` | Maximum tokens per response | `65536` |
| `DEBUG` | Enable debug logging | `false` |
| `STREAM` | Enable streaming responses | `false` |
| `THINKING` | Disable thinking mode for compatible APIs | `false` |

## Usage

Run the agent:

```bash
go run main.go
# or
./mcagent
```

### Interactive Commands

| Command | Description |
|---------|-------------|
| `exit` / `quit` / `q` | Exit the agent |

### Available Tools

The AI agent has access to the following tools:

- **`read_file`** - Read file contents with optional line range
- **`write_file`** - Create, overwrite, or append files
- **`bash`** - Execute shell commands (with security checks)

## Security

The agent implements several security measures:

- **Path Sandbox** - All file operations are restricted to the working directory
- **Command Filtering** - Dangerous commands (e.g., `rm -rf /`, `shutdown`) are blocked
- **Suspicious Command Warnings** - Flags commands like `sudo`, `chmod 777`

## Example Session

```
Tiny CC Agent (Go) -- cwd: /home/user/project
Type "exit" or "quit" to leave.

User: Create a Python hello world script

Assistant: I'll create a simple hello world script for you.

[tool: write_file]
path: hello.py
content: print("Hello, World!")

Created `hello.py` with a hello world script. You can run it with:
`python hello.py`

User: Run it

Assistant: [tool: bash]
command: python hello.py

Hello, World!
```

## Development

### Running Tests

```bash
go test ./...
```

### Project Structure

- `internal/agent` - Core agent implementation with tool loop
- `internal/api` - HTTP client for LLM API communication
- `internal/config` - Environment-based configuration loading
- `internal/security` - Sandbox and command validation
- `internal/tools` - Tool interface and implementations

## License

MIT License

## Acknowledgments

Inspired by [Claude Code](https://github.com/anthropics/claude-code) by Anthropic.
