package hash

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
)


func VerifyHash(expectedHex [32]byte, targetPath string) (bool, error){
	gotHex, err := hex.DecodeString(targetPath)
	if err!=nil || len(gotHex) != sha256.Size{
		return false, err
	}

	if bytes.Equal(expectedHex[:], gotHex){
		return true, nil
	}

	return false, nil
}