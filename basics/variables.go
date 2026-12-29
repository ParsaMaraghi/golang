package basics

import (
	"fmt"
)

var firstName string = "mohsen"

func main() {
	var age int
	var name string = "parsa"
	var name1 = "mamad"

	count := 24
	lastName := "maraghi"
	fmt.Println(firstName)

	// Default values
	//  Numeric type: 0
	//  boolean types: false
	//  string types: ""
	//  pointers,slices,maps,functions.structs : nil

	printname()

}

func printname() {
	firstName := "ali"
	fmt.Println(firstName)

}
