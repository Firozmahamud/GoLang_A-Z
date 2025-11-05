package main

import (
	// "fmt"

	"ecommerce/cmd"
)

// func homeHandler(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintln(w, "welcome to home page")
// }

// func aboutHandler(w http.ResponseWriter, r *http.Request) { //(ResponseWriter, *Request
// 	fmt.Fprintln(w, " About Us ")
// }

// type firoz int

func main() {

	// var f firoz
	// f = 10

	// fmt.Println(f)
	// var b int
	// b = int(f)
	// fmt.Println(b)

	cmd.Serve()

}
