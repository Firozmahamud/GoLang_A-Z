package main

import "fmt"	

func call() func(x,y int) {
	fmt.Println("call function")
	return add
}

func add(x,y int) {
	fmt.Println("add function")
	fmt.Println("sum=",x+y)}
func main() {
	fmt.Println("Hello, playground")
	call()(2,3)
	// sum:=call()//function expression
	// sum(2,3)
}