package main

import "fmt"

func main() {
	// age:= 15

	// if age >=18 {
	// 	fmt.Println("You are an adult")
	// } else {
	// 	fmt.Println("You are not an adult")
	// }

	a:=5

	switch a {
	case 1:
		fmt.Println("a is 1")
	case 2:
		fmt.Println("a is 2")
	case 3:
		fmt.Println("a is 3")
	default:
		fmt.Println("a is not 1,2 or 3")
	}

}