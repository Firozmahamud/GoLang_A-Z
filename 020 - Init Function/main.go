package main

import "fmt"

//declaring a global func
var(
	a=10
	b=10 
)
func main(){

	fmt.Println(a,b)

}

//init func

func init(){
	fmt.Println("inside init func","a=",a,"b=", b)

}

