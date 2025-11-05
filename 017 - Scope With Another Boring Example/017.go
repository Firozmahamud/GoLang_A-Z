package main

import "fmt"


func printRes(res int) {
	fmt.Println(res)
}
func main() {

	a := 10
	b:= 23

	add(5,6)
	add(a,b)

}

func add(x, y int){
	sum := x + y
	// return sum
	printRes(sum)
}
