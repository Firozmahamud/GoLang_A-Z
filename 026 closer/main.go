package main

import (
	"fmt"
)

const a = 12 //code segment => read only
var p = 100

func outer() func(){
	money := 100
	age:= 20

	fmt.Println("Age:", age)

	show:= func ()  {
		money = money + a + p
		//incr1()
		//100+12+100=212
		//212+12+100=324
		//incr2()
		//100+12+100=212
		fmt.Println("Money:", money)
		
	}
	return show
}

func call(){
	incr1 := outer()
	incr1()	
	incr1()	

	incr2 := outer()
	incr2()	
	incr2()	

} 

func main() {
	fmt.Println("now you are in main function")
	call()
}

// init function
func init() {
	fmt.Println("------closer -------")
	fmt.Println("========Bank==========")
}
/*
2phases
1. compilation phase (compile time)
2. execution phase(run time)

*************compile phase*************
**code segment**
1. global variable
a = 12

outer = func(){.....}
outerAnonymous1 = func(){.....}
call = func(){.....}
main = func(){.....}
init = func(){.....}

go build main.go => compile it => main
./main

*/

// go run main.go=> compile it => main => ./main
// go build main.go => compile it => main 