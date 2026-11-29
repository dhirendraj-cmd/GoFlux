package main

import (
	"fmt"
	"log"

	"github.com/dhirendraj-cmd/multiFiles-copying-project/internal"
)


func main(){
	dip := internal.NewDirectoryInput()
	
	paths, err := internal.ReadInputs(dip)
	if err!=nil{
		log.Fatal(err)
	}

	fmt.Println(paths.SrcDir)
	fmt.Println(paths.DestDir)

}