package main

import "fmt"

func main() {
//defined length of array
var num1 = [5]int{1,2,3,4,5}
//length of array is 5
fmt.Println(num1)

//undefined length of array
num2:= [...] string{"apple","orange","banana","grapes"}
fmt.Println(num2)
fmt.Println(len(num2)) //length of array is 4
fmt.Println(num2[1],"is my favourite fruit")

}