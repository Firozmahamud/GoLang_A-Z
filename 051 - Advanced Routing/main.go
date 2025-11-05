package main

import(
	"ecommerce/cmd"
)
// func homeHandler(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintln(w, "welcome to home page")
// }

// func aboutHandler(w http.ResponseWriter, r *http.Request) { //(ResponseWriter, *Request
// 	fmt.Fprintln(w, " About Us ")
// }

func main() {

	cmd.Serve()

}
