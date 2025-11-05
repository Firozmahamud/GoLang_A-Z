package main
import "fmt"

func add(num1 int, num2 int) int {
	sum := num1 + num2
	return sum
}

func getnumbers(n1,n2 int)(int, int) {
	sub := n1 - n2
	div := n1 / n2
	return sub, div
}

func main() {
	// fmt.Println("Hello, World!")
	a := 12
	b := 4

	print:= add(a,b)
	fmt.Println(print)

	p, q := getnumbers(a, b)
	fmt.Println("Subtraction:", p,", Division:",q)
	fmt.Println(p,q)
}