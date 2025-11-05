package main
 import "fmt"

 func print() {
	fmt.Println("welcome to go!")
}

func hello(name string){

	fmt.Println("Hello!",name)
}
func main() {
	// fmt.Println("Hello World!")
	hello("Firoz")
	print()// calling the function
}