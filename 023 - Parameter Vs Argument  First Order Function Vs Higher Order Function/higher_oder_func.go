package main

import "fmt"

// higher order function
// func processOperation(a, b int, op func(p, q int) int) int {
//     return op(a, b)
// }

func processOperation(a, b int, op func(p, q int)){
    // return op(a, b)
    op(a, b)
}

// corrected add function
// func add(x, y int) int {
//     return x + y
// }
// func add(x, y int) int {
// 	sum := x + y
// 	fmt.Println("sum=",sum)
// 	return sum
// }

func add(x, y int) {
	sum := x + y
	fmt.Println("sum=",sum)
	// return sum
}


func main() {
    // result := processOperation(2, 3, add)
    // fmt.Println("sum =", result)
	processOperation(2, 3, add)
}