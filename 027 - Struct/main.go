package main

import "fmt"

type User struct{
	Name string
	Age int
}

func main() {
	fmt.Println("This is struct func")

	var user1 User
	user1 = User{//instance or object
		Name: "Firoz",
		Age: 30,
	}
	user2:= User{//instance or object
		Name: "Mahamud",
		Age: 30,
	}
	fmt.Println("Name:",user1.Name,"age:",user1.Age)
	fmt.Println("Name:",user2.Name,"Age:",user2.Age)
}