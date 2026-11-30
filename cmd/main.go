package main

import "github.com/dhirendraj-cmd/multiFiles-copying-project/ui"

// "fmt"
// "log"

// "github.com/dhirendraj-cmd/multiFiles-copying-project/internal"


func main(){
	// dip := internal.NewDirectoryInput()
	
	// paths, err := internal.ReadInputs(dip)
	// if err!=nil{
	// 	log.Fatal(err)
	// }

	// lstsOfFiles, err := internal.MoveFiles(paths.SrcDir)
	// if err!=nil{
	// 	log.Fatal(err)
	// }

	// cnt, err := internal.CopyFunc(paths.SrcDir, paths.DestDir, lstsOfFiles)
	// if err!=nil{
	// 	log.Fatal(err)
	// }

	// fmt.Printf("Total %v files are copied successfully\n", cnt)

	ui.Run()

}