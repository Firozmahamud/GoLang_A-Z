package main
import "fmt"

func details(name string, age int, city string) {
	fmt.Println("Name:", name , ", Age:", fmt.Sprintf("%d", age) , ", City:", city)

	// name = "Firoz"
	// age = 25	
	// city = "Dhaka"
	// return name, age, city
	// This function is intended to return the details of a person.
}
func main(){
	// name:="firoz"
	// age:=25
	// city:="Dhaka"
	// fmt.Println("Name:", name + ", Age:", fmt.Sprintf("%d", age) + ", City:", city)
	// I used fmt.Sprintf("%d", age) to convert the integer 'age' to a string.
	// This allows concatenation with other strings in the Println statement.
	
	details("Firoz", 30, "dinajpur")
}
