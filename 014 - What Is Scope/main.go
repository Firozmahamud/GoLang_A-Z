package main

import "fmt"

//-------global scope start------
// var a = 20
// var b =30

var (
	a = 20
    b =30
)
//---------- global scope end ------

func add (x,y int)int{
	z := x + y
	fmt.Println(x,"+",y,"=",z)
	return z
}

func main() {

	//local scope start
	p := 30
	q := 40
	//local scope end
	fmt.Println("global scope")
	add(a, b)
	fmt.Println("local scope")
	add(p, q)

	//
	add(a, p) 
	//add (b,z)// This line will cause an error because z is not defined in the global scope

	
}