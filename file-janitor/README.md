Project Title: Go-Janitor
Concurrent File Organizer

What it is
A low-level CLI tool built in Go to fix a messy Downloads folder. Instead of moving files one-by-one, it uses Goroutines to handle everything at once. It’s built for speed and to be a "set it and forget it" utility for my own workstation.

How it works
Concurrency: Uses sync.WaitGroup to spawn a worker for every file found.

Safe Moves: Uses os.Rename for atomic moves and os.MkdirAll to ensure destination folders exist before shifting data.
Mapping: Automatically sorts files into Documents, Images, Archives, and Executables based on their extension.

Setup & Run
Bash
# Clone it
git clone https://github.com/yourusername/go-janitor
cd go-janitor

Quick Start
I've included a test_folder with some dummy files. Just run go run main.go ./test_folder to see the concurrency in action and watch the files get sorted instantly.

# Run it on a folder
go run main.go C:/Users/dirir/Downloads/test_folder