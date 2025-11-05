package main

import "fmt"

var(
	a = 12
	b = 15
)
/* standard function or named function start here */
func add(a,b int){
	fmt.Println(a+b)
}
/* standard function or named function end here */
func main(){
	b:=20// expression 
	// fmt.Println(a)
	fmt.Println(b) //20

	/* we invoke the add function here */
	add(5,6)

	/*anonymous function */
	/* Immediately Invoked Function Expression*/
	/* IIFE function */
	func(a,b int){ 
		fmt.Println("This is an anonymous function output:")
		c:=a+b
		fmt.Println(c)

	}(1,1)

}

func init(){
	// a= 55
	// b= 60
	// fmt.Println("b(init)=",b)
fmt.Println("I'll be Called First(init function)")
}