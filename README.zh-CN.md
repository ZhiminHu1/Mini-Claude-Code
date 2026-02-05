# Mini Claude Code

一个用 Go 语言编写的轻量级 AI 编程代理，灵感来自 Claude Code。它支持工具调用的交互式 AI 辅助编程。

[English](README.md) | 简体中文

## 功能特性

- **交互式 REPL** - 在终端中与 AI 助手对话
- **工具调用** - AI 可以执行文件操作和 Shell 命令
- **安全沙箱** - 路径验证和命令过滤，确保操作安全
- **精确文件编辑** - 支持精确的文本查找替换、插入和范围删除
- **任务管理** - 内置 Todo 系统，用于跟踪复杂任务和进度
- **跨平台** - 支持 Windows (PowerShell) 和类 Unix 系统 (Bash)
- **流式输出** - 可选的流式响应，实时显示输出

## 项目架构

```
mini_claude_code/
├── main.go           # 入口文件，REPL 循环
├── internal/
│   ├── agent/        # 核心代理逻辑和循环
│   ├── api/          # LLM API 通信客户端
│   ├── config/       # 配置管理
│   ├── models/       # 数据模型和类型
│   ├── security/     # 沙箱和命令验证
│   ├── tools/        # 工具实现（bash、文件操作、Todo 等）和注册表
│   └── utils/        # 通用工具函数
```

## 安装

### 前置要求

- Go 1.25 或更高版本
- 兼容的 LLM API 密钥（如 GLM-4）

### 从源码构建

```bash
git clone https://github.com/YOUR_USERNAME/mini_claude_code.git
cd mini_claude_code
go build -o mcagent
```

## 配置

在项目目录下创建 `.env` 文件：

```env
API_KEY=your_api_key_here
BASE_URL=https://open.bigmodel.cn/api/paas/v4
MODEL=glm-4.7
MAX_TOKENS=65536
DEBUG=false
STREAM=false
THINKING=false
```

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `API_KEY` | API 密钥 | *必填* |
| `BASE_URL` | API 基础地址 | `https://open.bigmodel.cn/api/paas/v4` |
| `MODEL` | 模型名称 | `glm-4.7` |
| `MAX_TOKENS` | 单次响应最大 token 数 | `65536` |
| `DEBUG` | 启用调试日志 | `false` |
| `STREAM` | 启用流式响应 | `false` |
| `THINKING` | 禁用思考模式（兼容 API） | `false` |

## 使用方法

运行代理：

```bash
go run main.go
# 或
./mcagent
```

### 交互命令

| 命令 | 说明 |
|------|------|
| `exit` / `quit` / `q` | 退出代理 |

### 可用工具

AI 代理可以使用以下工具：

- **`read_file`** - 读取完整的文件内容，支持指定行范围。
- **`write_file`** - 创建、覆盖或追加文件。
- **`bash`** - 在项目工作目录中执行 Shell 命令（带安全检查）。
- **`edit_text`** - 执行精确的文本编辑：支持 `replace`（查找替换）、`insert`（插入行后）或 `delete_range`（删除指定行范围）。
- **`TodoWrite`** - 更新共享的待办事项列表（支持 pending、in_progress、completed 状态），用于跟踪任务。

## 安全性

代理实现了多项安全措施：

- **路径沙箱** - 所有文件操作限制在工作目录内
- **命令过滤** - 危险命令（如 `rm -rf /`、`shutdown`）会被阻止
- **可疑命令警告** - 标记 `sudo`、`chmod 777` 等命令

## 使用示例

```
Tiny CC Agent (Go) -- cwd: /home/user/project
Type "exit" or "quit" to leave.

User: 创建一个 Python hello world 脚本

Assistant: 我来为你创建一个简单的 hello world 脚本。

[tool: write_file]
path: hello.py
content: print("Hello, World!")

已创建 `hello.py`。你可以运行它：
`python hello.py`

User: 运行它

Assistant: [tool: bash]
command: python hello.py

Hello, World!
```

## 开发

### 运行测试

```bash
go test ./...
```

### 项目结构

- `internal/agent` - 核心代理实现和工具循环
- `internal/api` - LLM API 通信的 HTTP 客户端
- `internal/config` - 基于环境变量的配置加载
- `internal/security` - 沙箱和命令验证
- `internal/tools` - 工具接口和实现（文件操作、Bash、Todo、文本编辑）

## 许可证

MIT License

## 致谢

灵感来自 Anthropic 的 [Claude Code](https://github.com/anthropics/claude-code)。
