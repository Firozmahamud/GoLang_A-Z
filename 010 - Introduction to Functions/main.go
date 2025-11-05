package main

import "fmt"

// func add(a, b int) int {
func add(a, b int) {
	sum := a + b
	fmt.Println("Sum:", sum)
	// return sum
}

func main() {
	a := 5
	b := 14

	// sum := a + b

	// result := add(5, 8) // Output: 13
	// result := add(a, b) // Output: 13
	// fmt.Println(result)
	// fmt.Println(add(5, 8))

	add(a, b) // Output: Sum: 19
	add(10, 15) // Output: Sum: 25
	
}