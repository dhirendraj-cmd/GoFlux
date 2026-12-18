package hash

import (
	"errors"
	"fmt"
)


var (
	ErrCompute = errors.New("compute error")
	ErrFile    = errors.New("file error")
	ErrVerify  = errors.New("verify error")
)


func ProcessFileHashing(refPath string, targetPath string) (string, error) {


	expectedHex, err := ComputeHash(refPath)
	if err != nil{
		return "computeErr", fmt.Errorf("hashing %s: %w", refPath, ErrCompute)
	}

	exists, err := isFileExists(targetPath)
	if err != nil{
		return "fileErr", fmt.Errorf("hashing %s: %w", targetPath, ErrFile)
	}

	if !exists{
		return "newFile", nil
	}

	match, err := VerifyHash(expectedHex, targetPath)
	if err != nil{
		return "verifyErr", fmt.Errorf("hashing %s: %w", targetPath, ErrVerify)
	}
	
	if match{
		return "Yes", nil
	} 

	return "No", nil
}

