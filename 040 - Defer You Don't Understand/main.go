package main

import "fmt"

func a() {
	a := 0

	fmt.Println("first:",a)//0
	defer fmt.Println("defer:", a) // defer statement এ a এর value তখনই capture হয় যখন defer statement execute হয়
	// a = a + 1
	a++
	fmt.Println("third:",a)//1
    return
}

func main() {
	a()

}