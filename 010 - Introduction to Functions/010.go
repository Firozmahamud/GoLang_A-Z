package main
import "fmt"
func add(num1 int, num2 int){
	sum:=num1+num2
	fmt.Println(sum)
}

func main(){
	a:= 25
	b:= 20
	// sum:=a+b
	// fmt.Println(a+b)// Output: 45
	// fmt.Println(sum)// Output: 45
	// fmt.Println("Hello World!")
	add(a,b)
	add(25,8)
}