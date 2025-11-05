package main

import "fmt"

func main() {
	fmt.Println("Variables and Data Types")
	// a:= 10
	// var b = 20

	// fmt.Println(a,b)

	/*
	int
	float32
	bool
	string
	*/
	// var a int= 20
	a := 15 //shorthand 
	a = 150 // don't use : for reassign

	// const b = "ok"
	b := "ok"
	b =" 3 "

	var x int = 25
	var y bool = false
	var z string = "hello"


	fmt.Println(a)//output 150
	fmt.Println(b)
	fmt.Println(x)
	fmt.Println(y)
	fmt.Println(z)
}