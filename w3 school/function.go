package main

import "fmt"

func details(name string,age int)(string,int){
	return name,age
}

func main() {

	name,age:=details("Firoz",25)
	fmt.Println(name,age)
	// fmt.Println("Hello World!")
}