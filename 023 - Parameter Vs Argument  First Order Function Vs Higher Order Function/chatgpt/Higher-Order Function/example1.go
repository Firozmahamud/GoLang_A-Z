//HOF
//উদাহরণ ১: ফাংশনকে আর্গুমেন্ট হিসেবে ব্যবহার

package main

import "fmt"

// হায়ার-অর্ডার ফাংশন
func applyOperation(a int, b int, op func(int, int) int) int {
	return op(a, b)
}

func add(x int, y int) int {
	return x + y
}

func multiply(x int, y int) int {
	return x * y
}

func main() {
	sum := applyOperation(5, 3, add)        // add ফাংশন পাঠানো হয়েছে
	product := applyOperation(5, 3, multiply) // multiply ফাংশন পাঠানো হয়েছে

	fmt.Println("Sum:", sum)
	fmt.Println("Product:", product)
}
