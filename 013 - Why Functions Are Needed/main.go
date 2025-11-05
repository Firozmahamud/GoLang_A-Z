package main

import "fmt"

func printWelcomeMessage() {
//print welcome message
	fmt.Println("Welcome to the Go Application!")
}
//get user name from user
func getUserName()string{
	var name string
	fmt.Println("Please enter your name:")
	fmt.Scanln(&name)
	return name
}

//get two numbers from user
func getTwoNumbers() (int, int) {
	var num1 int
	var num2 int

	fmt.Println("please enter the first number:")
	fmt.Scanln(&num1)
	fmt.Println("please enter the second number:")
	fmt.Scanln(&num2)

	// sum:= num1 + num2
	return num1, num2

}
func add(num1 int, num2 int)int{
	sum:= num1+num2
	return sum
}

func print(name string,sum int) {
	fmt.Println("Hello!", name)
	fmt.Println("Total:", sum)
}

func goodbyeMessage() {
	fmt.Println("Thank you for using the application!")
}

func main() {

printWelcomeMessage() 
name:=getUserName()
n1,n2 :=getTwoNumbers()
sum:=add(n1, n2)
print(name, sum)
goodbyeMessage()


//var name string
// name:=""
// fmt.Println("Please enter your name:")
// fmt.Scanln(&name)
// fmt.Println("Hello!", name)

}