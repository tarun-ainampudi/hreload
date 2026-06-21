# hreload

A lightweight hot-reload tool for Go and other compiled applications.

`hreload` watches your project for file changes, runs a build command, and automatically restarts the application whenever the build succeeds. It is designed to simplify local development by removing the need to manually rebuild and rerun your application after every change.

## Features

* Watches files and directories recursively
* Automatically rebuilds on file changes
* Restarts the application after successful builds
* Works on Windows, Linux, and macOS
* Ignores common directories such as: `.git, node_modules, vendor, bin, build, .vscode`
* Debounces rapid file events to avoid unnecessary rebuilds
* Cleans up child processes on shutdown
* Writes logs to both the terminal and `hotreload.log`

## Installation

Clone the repository and build the binary:

```bash
git clone https://github.com/tarun-ainampudi/hreload.git
cd hreload
go build -o hreload .
```

## Usage

```bash
./hreload --root <path> --build "<build_command>" --exec "<run_command>"
```

### Flags

| Flag      | Description                         |
| --------- | ----------------------------------- |
| `--root`  | Directory to watch                  |
| `--build` | Command used to build the project   |
| `--exec`  | Command used to run the application |

## Examples

### Linux / macOS

```bash
./hreload \
  --root ./project \
  --build "go build -o ./bin/server ./cmd/server" \
  --exec "./bin/server"
```

### Windows

```cmd
hreload.exe ^
  --root .\project ^
  --build "go build -o .\bin\server.exe .\cmd\server" ^
  --exec ".\bin\server.exe"
```

## Quick Test

The repository includes a sample Go server for testing.

Linux / macOS:

```bash
./fresh_run.sh
```

Windows:

```cmd
fresh_run.bat
```

## Running Tests

```bash
go test -v
```

## Requirements

* Go 1.20+ (or newer)
* Dependencies installed via:

```bash
go mod tidy
```

## License

This project is licensed under the MIT License.
