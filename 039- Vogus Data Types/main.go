package main

import "fmt"

func main() {
	fmt.Println("Vogus Data Types")

	// a:=10
	var a int8 = 127 //int8 range -128 to 127
	var b int16 = 32000 //int16 range -32768 to 32767 

	var x uint8 = 250 //range 0-255 can't assign any negative value here

	var y float32 = 2.8524
	var z float64 = 2.8524

	var flag bool = true // bool takes 8 bits
	fmt.Println(a , b , x , y , z, flag)


	// s :='❤️' //rune it will take 64 bits = 4 byte(unicode )
	r :='💕' // single qotation '' not ""
	// fmt.Println(s)
	fmt.Printf("%c \n", r)//character -> printf("%c", r)
	fmt.Printf("%d \n", a)//decimal ->d 
	fmt.Printf("%f \n", y) // float 
	fmt.Printf("%.3f \n", y) // 3 GHOR PORJONTO PRINT KORBE
	fmt.Printf("%v \n", flag)

	var msg string = "ok"

	fmt.Printf("**type of msg : %T\n",msg)

	ew:='😘'
	fmt.Printf("%c\n",ew)



}