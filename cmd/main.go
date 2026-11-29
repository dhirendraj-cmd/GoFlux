package main

import (
	
	"github.com/dhirendraj-cmd/multiFiles-copying-project/internal"
)


func main(){
	readSrc := internal.NewDirectoryInput()
	internal.ReadSrcInput(readSrc)

	readDest := internal.NewDirectoryInput()
	internal.ReadDestInput(readDest)




	// get dest directry details
	// fmt.Print("Ennter Destination Dir: ")
	// destDir := bufio.NewReader(os.Stdin)
	// readDest, _ := destDir.ReadString('\n')
	// fmt.Println("Entered Dest Dir: ", readDest)



}