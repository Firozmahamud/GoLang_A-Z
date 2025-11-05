package main

import "fmt"

func main() {
    localVar := "I am local scope to main()" // Local scope to main
    fmt.Println(localVar)
    // anotherFunction()
    // fmt.Println(anotherLocalVar) // Error: anotherLocalVar is not accessible here
}

// fmt.Println(localVar) // Error: localVar is not accessible here
func anotherFunction() {
    anotherLocalVar := "I am local to anotherFunction()"
    fmt.Println(anotherLocalVar)
}
