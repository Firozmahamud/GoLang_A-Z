package main

import "fmt"

func add(a, b int) {//a,b are parameters here
	sum := a + b
	fmt.Println(sum)
}
func main() {
	add(5, 4) //5,4 are arguments here, output 9

}