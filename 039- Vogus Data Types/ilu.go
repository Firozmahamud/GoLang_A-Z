package main

import "fmt"

func main() {
	x := '💕' // Ruin is single unicode point

	// s := "💕" // string is a collection of unicode points
	// s:="কিন্তু non-ASCII character যেমন বাংলা "ক", "你", "😊" এগুলো এক বাইটের বেশি জায়গা নেয়।"
	// s := 'Go ভাষা 😊'
	fmt.Printf("%c", x )
	// fmt.Printf("%c", s )
	// fmt.Println(rune(s))

	 s := "Go ভাষা 😊"   // string, কারণ একাধিক ক্যারেক্টার আছে
    fmt.Printf("%s\n", s) // %s ব্যবহার করবেন string প্রিন্ট করতে
    fmt.Printf("%s\n", s) 
	fmt.Printf("**type of msg : %T\n",s)

	y:= 'ক'

	fmt.Printf("%c\n",y)
}