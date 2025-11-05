/* 
	1.	parameter vs argument
	2.  first order function 
	    i.standard function or named function
		ii. anonymous function
		iii.IIFE
		iv. function expression
	3. Higher order function

	functional paradigm -> haskel,racket

	math -> logic (discrete mathematics)

	1.first order logic
	2.higher order logic

	##### logic #####

	1.Object (People,animal,car, etc -> everything which have existence)
	2. Property (color,weight,etc)
	3.Relation (between object)

	Statement

	### First order logic ###

	Rule: All customers must pay their bills.
	      All students must wear uniform.

	### Higher order logic ###
*/

package main
import ("fmt")

//higher order function
func processOperation(a, b int, operation func(p int, q int)) {
	operation(a, b)
}

func view(c int, d int){
	fmt.Println(c,d,"view function")
}
func add(x int, y int){
	 sum := x+y
	 fmt.Println("sum=",sum)
}

func sub(x int, y int){
	 sub := x-y
	 fmt.Println("sub=",sub)
}

func mul(x int, y int){
	 mul := x*y
	 fmt.Println("mul=",mul)
}
func div(x int, y int){
	 div := x/y
	 fmt.Println("div=",div)	
}
func main(){
	processOperation(2,1,add)
	processOperation(4,1,sub)
	processOperation(2,5,mul)
	processOperation(4,2,div)
	processOperation(4,2,view)
}