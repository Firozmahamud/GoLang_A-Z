package main

import (
	"fmt"
	"net/http"
)

func kHandler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w, "ok")

}

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/k", kHandler)
	fmt.Println("server is running on:3000")

	http.ListenAndServe(":3000",mux)
}