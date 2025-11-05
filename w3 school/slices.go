package main

import "fmt"
func main() {
//slice_name:=[]datatype{values}
temp:=[]int{1,2,3,4,5,6,7,8,9,10}
fmt.Println(temp)//[1 2 3 4 5 7 7 8 9 10]
fmt.Println("2nd element:",temp[1])//2
fmt.Println("length:",len(temp))//10
fmt.Println("capacity:",cap(temp))//10

temp2:=temp[3:5]
fmt.Println(temp2)//[4 5]
fmt.Println("length:",len(temp2))//2
fmt.Println("capacity:",cap(temp2))//7

}