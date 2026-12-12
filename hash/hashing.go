package hash

import (
	"fmt"
)


func ProcessFileHashing(refPath string, targetPath string) (bool, error) {
	expectedHex, err := ComputeHash(refPath)
	if err!=nil{
		return false, fmt.Errorf("Error computing hash %w", err)
	}


	if isFileExists(targetPath) == false{
		
	}
}

