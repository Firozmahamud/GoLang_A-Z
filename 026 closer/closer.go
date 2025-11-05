package main

import "fmt"

const a = 12 //code segment => read only
var p = 100

func outer() func(){
	money := 100
	age:= 20

	fmt.Println("Age:", age)

	// view := func(){
	// 	// total := money + a + p
	// 	// fmt.Println("Money:", total)

	// 	money := money + a + p
	// 	fmt.Println("Money:", money)
	// }
	// return view

	// money := 100
	// age:= 20

	// fmt.Println("Age:", age)

	dekho:= func ()  {
		money = money + a + p
		fmt.Println("Money:", money)
		
	}
	return dekho
}

func call(){
	ince1 := outer()
	ince1()
	ince1()
	ince2 := outer()
	ince2()
	ince2()
}
func main() {
	fmt.Println("now you are in main function")
	call()
}

func init() {
fmt.Println("====== Bank ======")
}
