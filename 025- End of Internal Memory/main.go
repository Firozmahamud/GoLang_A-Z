// 025 - End of Internal Memory

package main
import "fmt"

//global variable
var a = 10
const p = 20

func call(){
	add := func(x, y int) {
		sum := x + y
		fmt.Println(sum)
	}
	add(17, 20)
	add(a,p)
}

func main(){

	call()
	fmt.Println(p)
}

func init() {
	fmt.Println("I'll be Called First(init function)")
}
// 025 - End of Internal Memory