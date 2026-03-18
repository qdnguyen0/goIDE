# goIDE

A browser-based Go IDE with intelligent LSP features powered by gopls.

## Features

- Monaco Editor with Go syntax highlighting
- LSP integration (hover docs, auto-completion, go-to-definition, diagnostics)
- File explorer with context menu (create, rename, delete)
- Integrated terminal streaming `go run .` output via xterm.js
- Drag-and-drop file/folder upload
- Auto-save with 2-second debounce
- Keyboard shortcuts: Ctrl+S (save), Ctrl+Shift+B (run), Ctrl+Click (go to definition)

## Quick Start

Requires Go 1.22+ and [gopls](https://pkg.go.dev/golang.org/x/tools/gopls):

```bash
go install golang.org/x/tools/gopls@latest
go build -o goide .
./goide -addr :8080 -dir ./workspace
```

Then open [http://localhost:8080](http://localhost:8080).

The `-dir` flag sets the project workspace directory (defaults to `./workspace`, created automatically).

## Architecture

```
Browser (SPA)                        Go Server (:8080)                gopls
┌─────────────────┐                 ┌──────────────────┐           ┌─────────┐
│ Monaco Editor   │◄──WS /ws/lsp──►│ LSP Proxy        │◄─stdio──►│ gopls   │
│ File Explorer   │◄──REST /api/──►│ File Manager     │           │ serve   │
│ xterm.js Term   │◄──WS /ws/run──►│ Runner (go run)  │           └─────────┘
└─────────────────┘                 └──────────────────┘
```
