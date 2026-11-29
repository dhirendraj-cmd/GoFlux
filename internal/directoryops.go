package internal

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FileSystem interface {
	readSrcDir() string
	createDestDir() string
}

type fileSystemData struct{}


func (f fileSystemData) readSrcDir() string {
	homeDir, _ := os.UserHomeDir()

	fmt.Print("Enter Source Dir: ")
	srcDir := bufio.NewReader(os.Stdin)

	readSrc, _ := srcDir.ReadString('\n')
	readSrc = strings.TrimSpace(readSrc)

	readSrc = filepath.Join(homeDir, readSrc)

	return readSrc
}


func (f fileSystemData) createDestDir() string{
	homeDir, _ := os.UserHomeDir()

	fmt.Print("Enter Destination Dir: ")
	destDir := bufio.NewReader(os.Stdin)

	readDest, _ := destDir.ReadString('\n')
	readDest = strings.TrimSpace(readDest)

	readDest = filepath.Join(homeDir, readDest)

	return readDest
}


func Organiser(fs FileSystem) {
	srcDir := fs.readSrcDir()
	fmt.Println("Entered Src Directory is: ", srcDir)
	
	destDir := fs.createDestDir()
	fmt.Println("Entered Destination Directory is: ", destDir)
}
