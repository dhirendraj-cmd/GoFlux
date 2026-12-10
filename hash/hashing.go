package hash

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)


type Hashing interface{
	CreateHash() error
	CheckIdentical() error
}




func CreateHash(srcFile string) error {

	// its  returning error from here now
	fmt.Println("ENTERING in HASHING territory")
	f, err := os.Open(srcFile)
	if err!=nil{
		fmt.Println("Error while opening file for hashing", err)
		return fmt.Errorf("Error while opening file for hashing %w", err)
	}
	fmt.Println("BASE FILE >>>>>> ", f)
	defer f.Close()
	
	hashFile := sha256.New()
	_, err = io.Copy(hashFile, f)
	if err!=nil{
		fmt.Println("Error while hasing ... ", err)
		return fmt.Errorf("Error while hashing a file %v", f)
	}

	fmt.Println("HASH.HASH >>>>>>>>>>>>>>>> ", hashFile.BlockSize())

	
	checkSum := hashFile.Sum(nil)
	fmt.Printf("%x\n", checkSum)

	return nil
}