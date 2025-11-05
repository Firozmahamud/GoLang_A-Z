package main

import "fmt"

//pass by value
// pass by reference

func print(numbers *[3]int){
	fmt.Println(numbers)
	fmt.Println(numbers[0])//print array index
}



func main() {
	// // pointer
	// x := 20
	// fmt.Println("x:",x)//20

	// p :=&x 

	// *p = 30 // value at address p is changed to 30, means x is changed to 30
	// fmt.Println("x:",x)//30

	// fmt.Println("Address:",p)// p is the address of x
	// fmt.Println("Value at the address:",*p)// *=> value at address

	array:= [3]int{1,2,3}
	print(&array) //slicing the array to convert it into slice

}