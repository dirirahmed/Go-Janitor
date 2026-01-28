# Project: Go-Janitor: Concurrent File Organizer

### What it is
A high-performance CLI utility built in Go to automate directory cleanup. Unlike standard scripts, it leverages the Go concurrency model to perform hundreds of file operations simultaneously. It’s built for speed and to be a "set it and forget it" utility for my own workstation.

### Key Features
* **Reversibility (Undo):** Every session generates a `janitor_manifest.json`. If you don't like the result, use the `--undo` flag to restore every file to its exact original path.
***High Concurrency:** Uses **Goroutines** and `sync.WaitGroup` to process files in parallel, maximizing I/O throughput.

Safe Moves: Uses os.Rename for atomic moves and os.MkdirAll to ensure destination folders exist before shifting data.
Mapping: Automatically sorts files into Documents, Images, Archives, and Executables based on their extension.

Setup & Run
Bash
# Clone it
git clone https://github.com/dirirahmed/go-janitor
cd go-janitor

# Quick Start
I've included a test_folder with some dummy files. Just run go run main.go ./test_folder to see the concurrency in action and watch the files get sorted instantly.

# Run it on a folder
go run main.go C:/Users/dirir/Downloads/test_folder