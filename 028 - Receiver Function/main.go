package main

import "fmt"

type user struct {
	Name string//property
	Age  int//property
}

// print func
func printUserDetails(data user){
	fmt.Println("name:",data.Name)
	fmt.Println("age:", data.Age)


}

//receiver func

func (x user) print(){
	fmt.Println("name:",x.Name)
	fmt.Println("age:", x.Age)


}

//another receiver func

func (y user) call(a int){
	fmt.Println("name:",y.Name)
	fmt.Println("age:", y.Age)
	fmt.Println(a)


}

func main() {

	user1 := user{// object or instance
		Name: "Firoz",
		Age:  29,
	}

	user2 := user{
		Name: "Mahamud",
		Age: 2,

	}

	// printUserDetails(user1)
	// printUserDetails(user2)

	user1.print()
	user2.print()

	user1.call(5)



	// fmt.Println("name:",user1.Name)
	// fmt.Println("age:", user1.Age)
	// fmt.Println("age:", user2)

}