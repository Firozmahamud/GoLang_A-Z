package main

import (
	"fmt"

	"xyz.com/jog"
)

func main() {
	fmt.Println("Printing custom package")
	// add(10, 20)
	// jog.add(10, 20)
	jog.Name("Firoz")
	jog.Add(10, 20) // Using the jog package's add function
}