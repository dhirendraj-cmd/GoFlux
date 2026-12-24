package hash

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)


func VerifyHash(expectedHash [32]byte, targetPath string) (bool, error){
	fmt.Println("Verification process starting........", targetPath)

	f, err := os.Open(targetPath)
	if err!=nil{
		return false, nil
	}

	defer f.Close()

	h := sha256.New()
	_, err = io.Copy(h, f)
	if err != nil {
        return false, fmt.Errorf("error hashing target file: %w", err)
    }

	gothash := h.Sum(nil)

	if bytes.Equal(expectedHash[:], gothash){
		fmt.Println("SKIPPING COPYING, FILE ALREADY EXISTING WITH SAME HASH VALUE")
		return true, nil
	}

	return false, nil
}