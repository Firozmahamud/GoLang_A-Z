package main

import "fmt"

//global variable declaration start here
var (
	a = 10
	b = 20
)
//global variable declaration end here

// add function start
func add(x int, y int){
     res:= x + y
	 print(res)
}
// add function end

// print function start
func print(num int){
	fmt.Println(num)
}
// print function end

func main(){

 add(a,b)

}