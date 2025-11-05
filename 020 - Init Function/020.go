//Init Function
// you can't call init function, computer call this function automatically
package main
import"fmt"

var a = 10
var b = 70
func main() {
	fmt.Println(a) //print 20
	fmt.Println(b)//print 70
}
func init() {
	fmt.Println(a)//print 10
	a = 20
	fmt.Println("I'm the first Function executed", a)//print 20
}