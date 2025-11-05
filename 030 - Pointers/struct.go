package main

import "fmt"

// struct with pointer
type user struct{
	Name string
	Age int
}
//receiver func
//receiver func

func (x user) print(){
	fmt.Println("name:",x.Name)
	fmt.Println("age:", x.Age)


}
func main(){
fm:= user{
	Name: "firoz",
	Age: 29,
}
p:= &fm
// fmt.Println(*p)
// fmt.Println(fm.Name)

// print(fm)
n:=*p
n.print()
	
}