package main

import "fmt"

func calculate() (result int) {
	fmt.Println("calculate FIRST:", result)//0

	show := func() {
		result += 10
		fmt.Println("calculate defer result:", result) //15
	}

	defer show()
	result = 5

	P:= func ( a int) {
		fmt.Println("P:", a)//5
		
	}
	defer P(result)
	defer fmt.Println(result)//5

	fmt.Println("calculate second:", result)
	defer fmt.Println(5)
	return
}

func main() {
	a:= calculate()
	fmt.Println("main first:", a)

}