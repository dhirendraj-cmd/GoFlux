package hash

import (
	"errors"
	"fmt"
	"os"
)


func isFileExists(path string) (bool, error) {
	fmt.Println("inside file exists.....")
	_, err := os.Stat(path)
	if err==nil{
		fmt.Println("file exists so returning true")
		return true, nil
	}

	fmt.Println("why here")

	if errors.Is(err, os.ErrNotExist){
		return false, nil
	}

	return false, err

}
