package main
import "fmt"

// func add (num1 int, num2 int)int{
// jog:= num1+num2
// return jog
// }

func add(num1 int, num2 int)int{
	jog:= num1+num2
     return jog
}
func multiply(num1 int, num2 int)int{
	mil:= num1*num2
     return mil
}

func getnumbers(num1 int, num2 int)(int,int){

	sub:= num1-num2
	div:= num1/num2
	return sub,div
	
}
func main(){
	a:=12
	b:=4
	c:=14
	d:=15
	sum:= add(c,d)
	mul:= multiply(a,b)
	fmt.Println(sum)
	fmt.Println(mul)
	// fmt.Println("Hello World!")

	p,q:=getnumbers(a,b)
	fmt.Println(p,q)
}