package internal

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type DirectoryInput interface {
	readSrcDir() (string, error)
	createDestDir() (string, error)
}

type dirInputData struct{}

type DirectoryPaths struct{
	SrcDir string
	DestDir string
}


func (d dirInputData) readSrcDir() (string, error) {
	homeDir, _ := os.UserHomeDir()

	fmt.Print("Enter Source Dir: ")
	srcDir := bufio.NewReader(os.Stdin)

	readSrc, err := srcDir.ReadString('\n')
	if(err!=nil){
		return "", err
	}

	readSrc = strings.TrimSpace(readSrc)
	readSrc = filepath.Join(homeDir, readSrc)

	// check if source exists or not
	info, err := os.Stat(readSrc)
	if err!=nil{
		if os.IsNotExist(err){
			return "", fmt.Errorf("directory does not exist: %s", readSrc)
		}
		return "", err
	}

	if !info.IsDir(){
		return "", fmt.Errorf("path is not a directory: %s", readSrc)
	}

	return readSrc, nil
}


func (d dirInputData) createDestDir() (string, error){
	homeDir, _ := os.UserHomeDir()

	fmt.Print("Enter Destination Dir: ")
	destDir := bufio.NewReader(os.Stdin)

	readDest, err := destDir.ReadString('\n')
	if(err!=nil){
		return "", err
	}
	readDest = strings.TrimSpace(readDest)

	readDest = filepath.Join(homeDir, readDest)

	// create dir if not exists
	if _, err := os.Stat(readDest); os.IsNotExist(err){
		err := os.Mkdir(readDest, os.ModePerm)
		if err!=nil{
			return "", err
		}
	}

	return readDest, nil
}


func ReadInputs(dip DirectoryInput) (DirectoryPaths, error){
	srcDir, err := dip.readSrcDir()
	if err!=nil{
		return DirectoryPaths{}, fmt.Errorf("failed to read source directory: %w", err)
	}
	fmt.Println("Source Directory is: ", srcDir)

	fmt.Println()
	
	destDir, err := dip.createDestDir()
	if err!=nil{
		return DirectoryPaths{}, fmt.Errorf("failed to read destination directory: %w", err)
	}
	fmt.Println("Destination Directory is: ", destDir)
	fmt.Println()
	

	paths := DirectoryPaths{
		SrcDir: srcDir,
		DestDir: destDir,
	}

	return paths, nil
}
