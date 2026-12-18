package hash

import (

)



func ProcessFileHashing(refPath string, targetPath string) (string, error) {
	expectedHex, err := ComputeHash(refPath)
	if err != nil{
		return "computeErr", err
	}

	exists, err := isFileExists(targetPath)
	if err != nil{
		return "fileErr", err
	}

	if !exists{
		return "newFile", nil
	}

	match, err := VerifyHash(expectedHex, targetPath)
	if err != nil{
		return "verifyErr", err
	}
	
	if match{
		return "Yes", nil
	} 
	
	return "No", nil
}

