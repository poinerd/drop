package main

import (
	"os"
	"path/filepath"
	"fmt"
)




func getListInFolder(filepath string) []string {
	var fileList []string

	list, _ := os.ReadDir(filepath)
	for _, file := range list {
		if !file.IsDir() {
			fileList = append(fileList, file.Name())
		}
	}
	return fileList
}

func getSharingFolder()string{
	var folder string

	if len(os.Args) > 1 {
		folder = os.Args[1] 
		return folder
	} else{

		homeDir, err := os.UserHomeDir()
		if err != nil {
			fmt.Println("there was an error getting the desktop path")

		}
		homeFolder := filepath.Join(homeDir, "Desktop")
		return homeFolder
	}
}
