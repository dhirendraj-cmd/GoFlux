package internal

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/dhirendraj-cmd/multiFiles-copying-project/hash"
)


var (
	ErrCompute = errors.New("compute error")
	ErrFile    = errors.New("file error")
	ErrVerify  = errors.New("verify error")
)

func hashCopyFile(srcFile *os.File, srcPath, destPath string) error{
	_, err := hash.ComputeHash(srcFile.Name())
		if err!=nil{
			return fmt.Errorf("Error while opening file for hashing %w", err)
		}
		defer srcFile.Close()

		
		// creates same src file at destination
		destFile, err := os.OpenFile(
			destPath,
			os.O_WRONLY | os.O_CREATE | os.O_EXCL,
			0644,
		)
		if err != nil {
			// if os.IsExist(err) {
			// 	fmt.Printf("file already exists, skipping: %s", filepath.Base(destPath))
			// 	return nil
			// }
			return fmt.Errorf("failed to create destination file: %w", err)
		}
		defer destFile.Close()

		
		// copying the file from src to dest
		fmt.Println("Starting copying process......")
		_, err = io.Copy(destFile, srcFile)
		if err!=nil{
			return fmt.Errorf("Error while copying file from src file %v to dest file %v. The Error is %w", srcPath, destPath, err)
		}


		// flush file metadataa to disk means copy file operations from memory to disk
		if err := destFile.Sync(); err != nil {
			destFile.Close()
			return fmt.Errorf("failed to sync destination: %w", err)
		}

		// Close destination and check for errors
		if err := destFile.Close(); err != nil {
			return fmt.Errorf("failed to close destination: %w", err)
		}

	return nil
}


func copyAllFiles(srcPath string, destPath string) error {

	// open source file
	srcFile, err := os.Open(srcPath)
	if err!=nil{
		return fmt.Errorf("failed to open source file: %w", err)
	}

	res, err := hash.ProcessFileHashing(srcFile.Name(), destPath)
	if err != nil{
		switch{
		case errors.Is(err, ErrCompute):
			return fmt.Errorf("Computation Error %w", ErrCompute)
		case errors.Is(err, ErrFile):
        	return fmt.Errorf("File Exist Error %w", ErrFile)
		case errors.Is(err, ErrVerify):
        	return fmt.Errorf("Verification Error %w", ErrVerify)
		default:
			return fmt.Errorf("Unknown error")
		}
	}

	switch res{
		case 2:
			return hashCopyFile(srcFile, srcPath, destPath)
		case 4:
			fmt.Println("File Exists and have same hash value")
	}

	return nil

}


func copyEachFile(srcDir string, destDir string, filesToCopy []string) (int, error) {
	cnt := 0
	for _, file := range filesToCopy{
		srcPath := filepath.Join(srcDir, file)
		destPath := filepath.Join(destDir, file)

		err := copyAllFiles(srcPath, destPath)
		if err!=nil{
			return cnt, fmt.Errorf("Error while copying files %w", err)
		}
		fmt.Println("Copying ", filepath.Base(srcPath))
		cnt++
		if cnt==1{
			fmt.Printf("%v file is copied till now \n", cnt)
		} else{
			fmt.Printf("%v files are copied till now \n", cnt)
		}


	}

	return cnt, nil
}


func CopyFunc(srcDir string, destDir string, filesToCopy []string) (int, error){
	cnt, err := copyEachFile(srcDir, destDir, filesToCopy)
	if err!=nil{
		fmt.Println("Error in hashig in copyfunc")
		return 1, fmt.Errorf("Error while copying files %w", err)
	}

	fmt.Println("All Files Copied")

	return cnt, nil
}
