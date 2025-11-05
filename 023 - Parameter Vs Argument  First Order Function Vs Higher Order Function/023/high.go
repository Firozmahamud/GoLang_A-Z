/*task 01*/
/*
package main
import "fmt"


func higherOrderFunction(a, b int, operation func(p int, q int) int) int {
    return operation(a, b)
}

func add(a, b int)int{
    return a+b
}

func substract(a,b int)int{
    return a-b
}

func multiply(a,b int)int{
    return a*b
}


func main(){
    
    fmt.Println("sum=",higherOrderFunction(5,5,add))
    fmt.Println("sub=",higherOrderFunction(5,5,substract))
    fmt.Println("mul=",higherOrderFunction(5,5,multiply))
    
    

}
	*/

	package main

	import "fmt"
	

	//higher order function
	func processOperation(a, b float64, operation func(p, q float64) float64) float64 {
		return operation(a, b)
	}
func rectangleArea(length, width float64) float64 {
    return length * width
}

func rectanglePerimeter(length, width float64) float64 {
    return 2 * (length + width)
}

func main() {
    length := 10.5
    width := 5.2

    area := processOperation(length, width, rectangleArea)
    parimeter := processOperation(length, width, rectanglePerimeter)

    fmt.Println("Rectangle Area:", area)
    fmt.Println("Rectangle Perimeter:", parimeter)
}