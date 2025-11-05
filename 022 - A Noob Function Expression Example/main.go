package main

import "fmt"

var g =func(a,b int){
 sum:=a+b
 fmt.Println(sum)
}

func main() {
  g(3,4)//output 7
	// a:= 10//variable expression

	//anonymous func
	//function expression
	add:= func (a, b int) {
		sum := a + b
		fmt.Println(sum)
	}

	add(5,3)//output 8

}

func init() {
	fmt.Println("it'll called first(init function)")
}