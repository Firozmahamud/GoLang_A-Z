package main

import "fmt"

func printAnything(){
	fmt.Println("This is a function that prints anything!")
}

func name(name string) {
	fmt.Println("Hello!", name)
}

func main() {
	printAnything() // calling the function

	name("Firoz") // calling the function with an argument
}