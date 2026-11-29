package internal

import (
	"fmt"
	"os"
	// "github.com/dhirendraj-cmd/multiFiles-copying-project/internal/destdirs"
)


func moveFilesFromSrc(srcDir string) ([]string, error) {
	files, err := os.ReadDir(srcDir)
	if err!=nil{
		return nil, fmt.Errorf("Can't Read directory!!: %w", err)
	}

	// creating list of files
	var listOfFilesToCopy []string
	for _, file := range files{
		listOfFilesToCopy = append(listOfFilesToCopy, file.Name())
	}

	return listOfFilesToCopy, nil
}


func MoveFiles(srcDir string) ([]string, error){
	fileListToCopy, err := moveFilesFromSrc(srcDir)
	if err!=nil{
		return nil, fmt.Errorf("unable to append files to list %w", err)
	}

	return fileListToCopy, nil
}
