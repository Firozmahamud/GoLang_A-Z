package main

import "fmt"

// Global variable (unexported, accessible only in this package)
var globalVar = "I am a global variable"

func main() {
    fmt.Println(globalVar) // Accessible here
    // anotherFunction()
}

func anotherFunction() {
    fmt.Println(globalVar) // Accessible here too
}
