package hash

import (

)


func ProcessFileHashing(refPath string, targetPath string) error {
	expectedHex, err := ComputeHash(refPath)
	if err!=nil{
		return err
	}

	boolVal, err := isFileExists(targetPath)
	if err!=nil{
		return err
	}

	if boolVal == true{
		// actualHex, err := ComputeHash(targetPath)
		// if err!=nil{
		// 	return err
		// }

		VerifyHash(expectedHex, targetPath)
		
	}

	return nil

}

