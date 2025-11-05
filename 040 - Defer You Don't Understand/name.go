package main

import "fmt"

//named return value

// func sum(a,b int)int{
// 	result:= a+b
// 	return result
// }

//named return value
func calculate()(result int){
	fmt.Println("FIRST:",result)

	// defer func(){
	// 	result +=10
	// 	fmt.Println("defer result:",result) //15
		
	// }()

	show := func(){
		result +=10
		fmt.Println("defer result:",result) //15
		
	}
	
	defer show()
	result=5
	fmt.Println("second:",result)
	return
}

// just return type
func calc() int{
	result:= 0
	fmt.Println("calc FIRST:",result)

	show := func(){
		result +=10
		fmt.Println("calc defer result:",result) //15
		
	}
	
	defer show()
	result=5
	fmt.Println("calc second:",result)
	return result //5
}

/*
		named return values
	1. all codes execute
	2. defer function store kora hobe magic box e 
	3. return all defer functions execute korbe 
	4. return korbe named variables gular values 

		just return types
	1. all codes execute
	2. defer function store kora hobe magic box e
	3. return values are evaluated at this time (store the return value) 
	4. all defer functions execute korbe
*/

func sum (a,b int)(result int){
	result = a+b
	return 
}

func main(){
	// res:= sum(10,20)
	// fmt.Println(res)
	a:= calculate()
	fmt.Println("main first:",a)

	b:= calc()
	fmt.Println("main second:",b)
}