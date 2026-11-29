package internal

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type DirectoryInput interface {
	readSrcDir() string
	createDestDir() string
}

type dirInputData struct{}


func (d dirInputData) readSrcDir() string {
	homeDir, _ := os.UserHomeDir()

	fmt.Print("Enter Source Dir: ")
	srcDir := bufio.NewReader(os.Stdin)

	readSrc, _ := srcDir.ReadString('\n')
	readSrc = strings.TrimSpace(readSrc)

	readSrc = filepath.Join(homeDir, readSrc)

	return readSrc
}


func (d dirInputData) createDestDir() string{
	homeDir, _ := os.UserHomeDir()

	fmt.Print("Enter Destination Dir: ")
	destDir := bufio.NewReader(os.Stdin)

	readDest, _ := destDir.ReadString('\n')
	readDest = strings.TrimSpace(readDest)

	readDest = filepath.Join(homeDir, readDest)

	return readDest
}


func ReadSrcInput(dip DirectoryInput) {
	srcDir := dip.readSrcDir()
	fmt.Println("Entered Src Directory is: ", srcDir)
}

func ReadDestInput(dip DirectoryInput){
	destDir := dip.createDestDir()
	fmt.Println("Entered Destination Directory is: ", destDir)
}
