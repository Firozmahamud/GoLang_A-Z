package main

import"fmt"

func main(){
	// // slice literal
	// s:=[]int{1,2,3}//slice literal
	// fmt.Println("slice:",s,"length:",len(s),"cap",cap(s))//slice:[1,2,3] length:3 cap:3

	//slice with make func with len
	// s:= make([]int,3)//[0,0,0],len=3, cap=3
	// s[0]= 5

	// fmt.Println(s)
	// fmt.Println(len(s))
	// fmt.Println(cap(s))
	//slice with make func len and cap

	// s:= make([]int,3,5)//[0,0,0] len=3 cap=5
	// fmt.Println(s,len(s),cap(s))
	// s[0]=4
	// s[2]=3
	// fmt.Println(s)

	//empty slice or nill slice

	var x[] int 
	s1 := append(x,1,2,3)//[1,2,3]
	fmt.Println(x)
	fmt.Println(s1)



}