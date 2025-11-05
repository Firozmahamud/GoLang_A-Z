/* Function expression or Assign Function in variable */
package main

import "fmt"

func sum(){
	add(5,3)
}

func add(a,b int){
	fmt.Println(a+b)
}
func main() {
	sum()
/* Function expression or Assign Function in variable */
//a:= 10 // variable expression 
/* anonymous function starts here*/

add := func (a,b int)  { // function expression
	c:=a+b
	fmt.Println(c)
 }
/* anonymous function ends here*/

	add(10,20)
	
}

func init(){
	fmt.Println("I'll be Called First(init function)")
}