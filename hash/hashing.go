package hash

import (
	"errors"
	"fmt"
)


type FileStatus int


const (
    StatusComputeErr FileStatus = iota
    StatusFileErr
    StatusNewFile
    StatusVerifyErr
    StatusMatch
    StatusNoMatch
)

var (
	ErrCompute = errors.New("compute error")
	ErrFile    = errors.New("file error")
	ErrVerify  = errors.New("verify error")
)

func (s FileStatus) String() string{
	names := [...]string{
		"computeErr", "fileErr", "newFile",
        "verifyErr", "Yes", "No",
	}

	if int(s) < len(names) {
        return names[s]
    }

	return "unknown"
}


func ProcessFileHashing(refPath string, targetPath string) (FileStatus, error) {
	fmt.Println("TARGET PATH>>>>>>>>>>>>>>> ", targetPath)
	fmt.Println("REFERENCE PATH>>>>>>>>>>>>>>> ", targetPath)

	expectedHash, err := ComputeHash(refPath)
	if err != nil{
		return StatusComputeErr, fmt.Errorf("hashing %s: %w", refPath, ErrCompute)
	}

	exists, err := isFileExists(targetPath)
	if err != nil{
		return StatusFileErr, fmt.Errorf("hashing %s: %w", targetPath, ErrFile)
	}

	if !exists{
		return StatusNewFile, nil
	}

	match, err := VerifyHash(expectedHash, targetPath)
	if err != nil{
		return StatusVerifyErr, fmt.Errorf("hashing %s: %w", targetPath, ErrVerify)
	}
	
	if match{
		return StatusMatch, nil
	} 

	return StatusNoMatch, nil
}

