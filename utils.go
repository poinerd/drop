package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func getListInFolder(dirPath string) []string {
	var fileList []string

	list, err := os.ReadDir(dirPath)
	if err != nil {
		fmt.Printf("Error reading directory %s: %v\n", dirPath, err)
		return fileList
	}

	for _, file := range list {
		if !file.IsDir() {
			fileList = append(fileList, file.Name())
		}
	}
	return fileList
}

func getSharingFolder() string {
	if len(os.Args) > 1 {
		return filepath.Clean(os.Args[1])
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error getting the home directory, defaulting to current directory:", err)
		return "."
	}

	return filepath.Join(homeDir, "Desktop")
}