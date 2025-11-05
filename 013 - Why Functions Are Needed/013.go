//why we need function in go
package main
import "fmt"
	//Print welcome MSG
	func printwelcome () {
	fmt.Println("Welcome to the GO application")
    }

//get user input
    	func Getuser_name() string {
		var name string
		fmt.Println("Please enter your name:")
		fmt.Scanln(&name)
		return name
	}
//get user input for numbers
func Get_numbers() (int,int) {
	var num1 int
	var num2 int
	fmt.Println("please enter first number:")
	fmt.Scanln(&num1)
	fmt.Println("please enter second number:")
	fmt.Scanln(&num2)
	
	 return num1,num2
	
}
func get_math_operation() string {
	var operation string
	fmt.Println("Please enter the operation(+,-,*,/) you want to perform:")
	fmt.Scanln(&operation)
	return operation
}

func display(num1 int, num2 int, operation string) {
	switch operation {
	case "+":
		total := num1+num2
		// fmt.Println(total)
	fmt.Println("Total of", num1, operation, num2, "=", total)

	case "-":
		total := num1-num2
		// fmt.Println(total)
	fmt.Println("Total of", num1, operation, num2, "=", total)


	case "*":
		total := num1*num2
		// fmt.Println(total)
	fmt.Println("Total of", num1, operation, num2, "=", total)


	case "/":
		total := num1/num2
		// fmt.Println(total)
	fmt.Println("Total of", num1, operation, num2, "=", total)
	default :
		fmt.Println("Invalid operation")


	}
	
}
func main() {
	printwelcome()
	name:= Getuser_name()
	num1, num2 := Get_numbers()
	operation:= get_math_operation()

	

	// var num1 int
	// var num2 int
	// fmt.Println("please enter first number:")
	// fmt.Scanln(&num1)
	// fmt.Println("please enter second number:")
	// fmt.Scanln(&num2)
	// total := num1+num2
	fmt.Println("Hello", name)

	display(num1, num2, operation)

	// switch operation {
	// case "+":
	// 	total := num1+num2
	// 	// fmt.Println(total)
	// fmt.Println("Total of", num1, operation, num2, "=", total)

	// case "-":
	// 	total := num1-num2
	// 	// fmt.Println(total)
	// fmt.Println("Total of", num1, operation, num2, "=", total)


	// case "*":
	// 	total := num1*num2
	// 	// fmt.Println(total)
	// fmt.Println("Total of", num1, operation, num2, "=", total)


	// case "/":
	// 	total := num1/num2
	// 	// fmt.Println(total)
	// fmt.Println("Total of", num1, operation, num2, "=", total)
	// default :
	// 	fmt.Println("Invalid operation")


	// }
	// fmt.Println("Total of", num1, operation, num2, "=", total)
	// fmt.Println("Total = ", total)
	fmt.Println("Goodbye", name, "! Thanks for using the GO Calculator application")
}