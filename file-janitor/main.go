package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Extension map for sorting
var extensions = map[string]string{
	".pdf":  "Documents",
	".docx": "Documents",
	".txt":  "Documents",
	".jpg":  "Images",
	".png":  "Images",
	".zip":  "Archives",
	".exe":  "Executables",
}

func moveFile(targetDir string, file os.DirEntry, wg *sync.WaitGroup) {
	defer wg.Done()

	if file.IsDir() {
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Name()))
	folderName, exists := extensions[ext]
	if !exists {
		folderName = "Others"
	}

	destPath := filepath.Join(targetDir, folderName)
	os.MkdirAll(destPath, 0755)

	oldPath := filepath.Join(targetDir, file.Name())
	newPath := filepath.Join(destPath, file.Name())

	if err := os.Rename(oldPath, newPath); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Sorted: %s\n", file.Name())
	}
}

func main() {
	// Use CLI arg for path, fallback to local test_folder
	targetDir := "./test_folder"
	if len(os.Args) > 1 {
		targetDir = os.Args[1]
	}

	files, err := os.ReadDir(targetDir)
	if err != nil {
		fmt.Println("Folder not found.")
		return
	}

	var wg sync.WaitGroup
	for _, file := range files {
		wg.Add(1)
		go moveFile(targetDir, file, &wg)
	}

	wg.Wait()
	fmt.Println("Cleaned up.")
}
