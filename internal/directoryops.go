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
	if _, err := os.Stat(readSrc); os.IsNotExist(err){
		if err!=nil{
			return "", err
		}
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


func ReadInputs(dip DirectoryInput) error{
	srcDir, err := dip.readSrcDir()
	if err!=nil{
		return fmt.Errorf("failed to read source directory: %w", err)
	}
	fmt.Println("Source Directory is: ", srcDir)


	destDir, err := dip.createDestDir()
	if err!=nil{
		return fmt.Errorf("failed to read destination directory: %w", err)
	}
	fmt.Println("Destination Directory is: ", destDir)

	return nil
}
