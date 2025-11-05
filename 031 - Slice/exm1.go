package main
import "fmt"

func main(){

	var x []int

	x= append(x, 1)//[1], cap=1, len 1
	x= append(x, 2)//[1,2], cap =2,len =2
	x= append(x, 3)//[1,2,3], cap=4,len=3
	// fmt.Println("Before declier",x,len(x),cap(x))

	y:=x//[1 2 3] len 3, cap 4
	// fmt.Println("After diclear y ",y)

	x= append(x, 4)//[1,2,3,4], cap=4,len=4
	// fmt.Println("after append",x,len(x),cap(x))
	// fmt.Println("after append",y,len(y),cap(y))

	y= append(y, 5)
	x[0]=10
	// fmt.Println("After declier",x)
	fmt.Println("y slice",y,len(y),cap(y))//[1 2 3 5] len=4, cap=4
}