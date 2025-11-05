package main

import "fmt"

//standard/named func
// func add(a, b int) {
// 	sum := a + b
// 	fmt.Println(sum)
// }

//main func
func main(){

	//anonymous func
	// immediately invoked function expression(IIFE)
	func (a,b int) {
		sum := a + b
		fmt.Println(sum)
	}(2,5) //output 7

// add(5,4)//output 9

}

//init func
func init(){
	fmt.Println("i'll be called first")

}

