package main
 import "fmt"

func main() {
	age := 40

	// if age >= 18 {
	// 	fmt.Println("You are allowed to vote.")
	// }else {
	// 	fmt.Println("You are not allowed to vote.")
	// }
	switch age {
	case 10:
		fmt.Println("You are 10 years old.")
	case 20, 30:
		fmt.Println("You are in 20-30 years old.")
	default:
		fmt.Println("You are not 10 or 20 years old.")
	}
}