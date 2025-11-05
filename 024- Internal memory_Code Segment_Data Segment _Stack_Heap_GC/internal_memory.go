package main
import "fmt"

var a = 10

func math(x,y int){
	fmt.Println(x+y)
}
func main(){

	math(8,4)
	math(a,3)
}
 func init() {
	fmt.Println("I'll be Called First(init function)")
 }
