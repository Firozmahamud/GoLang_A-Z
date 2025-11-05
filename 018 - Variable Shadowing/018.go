//Variable Shadowing 
package main
import "fmt"
var a = 10
func main() {
	age:= 20
	if age>18{
		a:= 30
		fmt.Println(a)//Variable Shadowing print 30
	}
	fmt.Println(a)//print 10
}