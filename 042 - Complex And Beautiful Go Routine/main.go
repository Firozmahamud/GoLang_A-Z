package main

import (
	"fmt"
	"time"
)

var a =12
const b = 100
func printhello(num int){
	fmt.Println("Hello Firoz", num)
}

func main(){
	go fmt.Println("------complex and beautiful go routine-------")
	go printhello(1)
	go printhello(2)
	go printhello(3)
	go printhello(4)
	go printhello(5)

	time.Sleep(5 * time.Second)
}