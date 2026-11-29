package main

import (
	"log"

	"github.com/dhirendraj-cmd/multiFiles-copying-project/internal"
)


func main(){
	dip := internal.NewDirectoryInput()
	if err := internal.ReadInputs(dip); err!=nil{
		log.Fatal(err)
	}

}