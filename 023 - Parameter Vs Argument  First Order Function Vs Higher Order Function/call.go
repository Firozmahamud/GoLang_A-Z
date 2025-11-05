package main
import "fmt"

func call() func (int,int){
	return add

}
func add(a,b int){
	sum:= a+b
	fmt.Println("sum=",sum)
}

func main(){
	sum:=call() //function call kora k bole function expression
	sum(2,3)

}