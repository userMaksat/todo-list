# 📝 Todo List App (Wails + React)

[![CI](https://github.com/userMaksat/todo-list/actions/workflows/ci.yml/badge.svg)](https://github.com/userMaksat/todo-list/actions/workflows/ci.yml)

A desktop todo list application with a Go backend and a React frontend, built with [Wails](https://wails.io).

## Features

- Add tasks with a title, deadline and priority (low / medium / high)
- Mark tasks as done and back; done tasks move to their own section
- Delete tasks with a confirmation dialog
- Filter by status (all / active / complete) and by deadline (today / this week / overdue)
- Sort by added date or priority
- Tasks persist automatically between runs

## Demo

[▶ Watch the demo](assets/demo.webm)

## Architecture

```
main.go            Wails bootstrap, data file location
app.go             Bindings exposed to the frontend (thin layer)
internal/store/    Task domain logic and JSON persistence:
                   validation, ID assignment, filtering and
                   sorting, atomic writes, safe for concurrent
                   use
frontend/          React UI (Vite)
```

Tasks are stored as JSON in the user configuration directory
(e.g. `~/Library/Application Support/todo-list/tasks.json` on macOS,
`~/.config/todo-list/tasks.json` on Linux). The file is written
atomically, so an interrupted save can never corrupt existing data.

## Build & Run

### Prerequisites

- Go
- Node.js & npm
- [Wails CLI](https://wails.io/docs/gettingstarted/installation)

### Clone

```bash
git clone https://github.com/userMaksat/todo-list.git
cd todo-list
```

### Run in development mode

```bash
wails dev
```

### Build

```bash
# macOS / Windows
wails build

# Ubuntu 24.04
wails build -tags webkit2_41
./build/bin/todo-list
```

## Development

```bash
go test ./...   # backend test suite
go vet ./...    # static analysis
```

CI runs formatting, vet, build and tests on every push and pull request.

## License

MIT — see [LICENSE](LICENSE).
