# HotReload CLI

A highly responsive, custom-built hot-reloading CLI tool for developers. `hotreload` watches a project folder for file changes and automatically rebuilds and restarts your application.

## Features

- **Language Agnostic**: Bring your own build and execution commands. Works with Go, Node, Java, Python, and more.
- **Recursive Watching**: Automatically watches all subfolders starting from the `--root`.
- **Dynamic Folders**: Automatically detects and watches new folders added at runtime.
- **Smart Filtering**: Ignores `.git`, `node_modules`, typical binary outputs (`bin/`, `obj/`), and editor temp files (`~`, `.swp`, `.tmp`).
- **Debounced Execution**: Intelligent 200ms debounce buffer. Hitting "save" rapidly multiple times only triggers one build, saving CPU.
- **Graceful & Stubborn Termination**: When code changes, the running server is terminated. The manager tries `SIGTERM` first, waits briefly, and escalates to `SIGKILL` for stubborn processes. It utilizes process groups to ensure all child processes are cleaned up, preventing port-in-use errors.
- **Loop Protection**: If the executing server crashes repeatedly in under 1 second, `hotreload` enforces a brief timeout to prevent run-away CPU usage loops.

## Installation

### Using Go Install (Recommended)

If you have Go installed, you can install the tool directly to your `$GOPATH/bin`:

```bash
go install github.com/rohith1832/hotreload@latest
```

### From Source

```bash
git clone https://github.com/rohith1832/hotreload.git
cd hotreload
make build
```

## Usage

Command Parameters:
*   `--root`: Directory to watch for changes.
*   `--build`: The command used to compile/build your project.
*   `--exec`: The command used to run your built artifact.

### Examples

**Go (using the provided test server):**
```bash
./hotreload --root ./testserver --build "go build -o ./testserver/server ./testserver/main.go" --exec "./testserver/server"
```

**Node / React (Example):**
```bash
./hotreload --root ./src --build "npm run build" --exec "npm start"
```

## Architecture

*   **Watcher**: Wraps `fsnotify` to track recursive directories dynamically.
*   **Orchestrator**: Maintains the state machine (building vs. running) and handles debouncing and loop protection.
*   **Process Manager**: Manages executing OS commands and terminating process groups securely.

## Bonus Features Implemented

*   Support dynamic folder addition/deletion ✅
*   Rapid restart loop protection ✅
*   Stubborn process handling (SIGTERM/SIGKILL sequence) ✅
*   Killing child processes via Process Groups ✅
