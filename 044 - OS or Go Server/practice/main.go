package main

import (
	"fmt"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request){
fmt.Fprintln(w, "welcome to home page")
}

func main() {
	mux:=http.NewServeMux()
	mux.HandleFunc("/home", homeHandler)

	fmt.Println("server is running on:3000")
	// err:= http.ListenAndServe(":8080",mux)
	err:=http.ListenAndServe(":3000", mux)
	if err!= nil{
		fmt.Println("Error starting server:", err)
	}
	
}