package hash

import (
	"fmt"
	"os"
	"crypto/sha256"
	"io"
)

func ComputeHash(srcFile string) ([32]byte, error) {

	fmt.Println("ENTERING in HASHING territory")
	f, err := os.Open(srcFile)
	if err!=nil{
		fmt.Println("Error while opening file for hashing", err)
		return [32]byte{}, fmt.Errorf("Error while opening file for hashing %w", err)
	}
	fmt.Println("BASE FILE >>>>>> ", f.Name())

	defer f.Close()
	
	hashFile := sha256.New()
	_, err = io.Copy(hashFile, f)
	if err!=nil{
		fmt.Println("Error while hasing ... ", err)
		return [32]byte{}, fmt.Errorf("Error while hashing a file %v", f)
	}

	var checkSum [32]byte

	copy(checkSum[:], hashFile.Sum(nil))
	fmt.Printf("%x\n", checkSum)

	
	return checkSum, nil
}