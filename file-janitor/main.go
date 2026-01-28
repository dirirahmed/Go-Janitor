package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// MoveRecord tracks original and new paths for the Undo feature
type MoveRecord struct {
	Original string `json:"original"`
	Current  string `json:"current"`
}

// Fixed map syntax: Each extension must map to a single string value
var extensions = map[string]string{
	".pdf":  "Documents",
	".docx": "Documents",
	".txt":  "Documents",
	".jpg":  "Images",
	".png":  "Images",
	".jpeg": "Images",
	".gif":  "Images",
	".bmp":  "Images",
	".zip":  "Archives",
	".exe":  "Executables",
}

func main() {
	undoMode := flag.Bool("undo", false, "Revert the last organization session")
	targetDir := flag.String("path", "./test_folder", "Directory to organize")
	flag.Parse()

	if *undoMode {
		undoChanges(*targetDir)
		return
	}

	organizeFiles(*targetDir)
}

func organizeFiles(targetDir string) {
	files, err := os.ReadDir(targetDir)
	if err != nil {
		fmt.Printf("Error reading directory: %v\n", err)
		return
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	history := []MoveRecord{}

	for _, file := range files {
		// Ignore directories and the manifest file itself
		if file.IsDir() || file.Name() == "janitor_manifest.json" {
			continue
		}

		wg.Add(1)
		go func(f os.DirEntry) {
			defer wg.Done()
			ext := strings.ToLower(filepath.Ext(f.Name()))

			folder, ok := extensions[ext]
			if !ok {
				folder = "Others"
			}

			oldPath := filepath.Join(targetDir, f.Name())
			newDir := filepath.Join(targetDir, folder)
			newPath := filepath.Join(newDir, f.Name())

			// Ensure thread-safe directory creation
			if err := os.MkdirAll(newDir, 0755); err != nil {
				fmt.Printf("Failed to create folder %s: %v\n", folder, err)
				return
			}

			if err := os.Rename(oldPath, newPath); err == nil {
				mu.Lock()
				history = append(history, MoveRecord{Original: oldPath, Current: newPath})
				mu.Unlock()
				fmt.Printf("Sorted: %s -> %s\n", f.Name(), folder)
			} else {
				fmt.Printf("Failed to move %s: %v\n", f.Name(), err)
			}
		}(file)
	}
	wg.Wait()

	// Save state for Undo feature [cite: 15]
	if len(history) > 0 {
		data, _ := json.MarshalIndent(history, "", "  ")
		manifestPath := filepath.Join(targetDir, "janitor_manifest.json")
		os.WriteFile(manifestPath, data, 0644)
		fmt.Println("Cleaned up. Manifest saved for Undo.")
	} else {
		fmt.Println("No files were moved.")
	}
}

func undoChanges(targetDir string) {
	manifestPath := filepath.Join(targetDir, "janitor_manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		fmt.Println("No manifest found to undo.")
		return
	}

	var history []MoveRecord
	if err := json.Unmarshal(data, &history); err != nil {
		fmt.Printf("Error reading manifest: %v\n", err)
		return
	}

	for _, record := range history {
		if err := os.Rename(record.Current, record.Original); err == nil {
			fmt.Printf("Reverted: %s\n", filepath.Base(record.Original))
		} else {
			fmt.Printf("Failed to revert %s: %v\n", filepath.Base(record.Current), err)
		}
	}

	os.Remove(manifestPath)
	fmt.Println("Undo complete.")
}
