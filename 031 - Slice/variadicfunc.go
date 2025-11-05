package main

import "fmt"

//variadic func
func print (num ... int){
	fmt.Println(num)
	fmt.Println(len(num))
	fmt.Println(cap(num))
}

func main() {
	print(1,2,3,4,5)

}