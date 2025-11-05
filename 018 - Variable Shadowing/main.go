package main

import "fmt"

//declaring a global variable
var a = 10
func main(){
	age:=33

	if age >18{
		a:="you are adult"
		fmt.Println(a)//shadowing a variable output: you are adult
	}
	fmt.Println(a)//global variable output:10

}