//উদাহরণ ২: ফাংশন থেকে আরেকটা ফাংশন ফেরত দেওয়া

package main

import "fmt"

// হায়ার-অর্ডার ফাংশন যেটা ফাংশন রিটার্ন করে
func multiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func main() {
	double := multiplier(2) // নতুন ফাংশন তৈরি হলো
	triple := multiplier(3)

	fmt.Println(double(5)) // 10
	fmt.Println(triple(5)) // 15
}
