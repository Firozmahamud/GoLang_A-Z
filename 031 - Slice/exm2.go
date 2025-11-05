package main

import "fmt"
func changleSlice(a []int)[]int{
	a[0]= 10
	a = append(a, 11)
	return a
}
func main() {
	x := []int{1, 2, 3, 4, 5}
	x = append(x, 6)
	x = append(x, 7)

	a := x[4:]

	y:= changleSlice(a) 

	fmt.Println(x)//[1,2,3,4,10,6,7]
	fmt.Println(y)//[10,5,6,7,11]

	fmt.Println(x[0:8])//[1 2 3 4 10 6 7 11]

}