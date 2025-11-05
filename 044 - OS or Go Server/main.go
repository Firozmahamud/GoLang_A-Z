package main

import (
	"fmt"
	"net/http"
)
func helloHandler(w http.ResponseWriter, r *http.Request){
fmt.Fprintln(w, "Hello World")
}
func aboutHandler(w http.ResponseWriter, r *http.Request){
fmt.Fprintln(w, "I'm Firoz Mahamud. I love coding")
}

func fmHandler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w, "this is fmHandler")
}

func main(){

	mux:= http.NewServeMux()//router
	mux.HandleFunc("/hello", helloHandler)//route
	mux.HandleFunc("/about", aboutHandler)//route

	// x:= http.NewServeMux()
	mux.HandleFunc("/fm",fmHandler)
    // http.ListenAndServe(":3000", x)
	//starting server

	fmt.Println("Server running on :3000")

	err:= http.ListenAndServe(":3000", mux)
	if err!= nil{
		fmt.Println("Error starting server:", err)
	}
}