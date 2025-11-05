package main
import (
"fmt"

)

func main() {
//create an array
var num = [] int{1,2,3,4,5}
fmt.Println("Original Array:",num) // [1 2 3 4 5]

// create a slice
colors := []string{"Red", "Green", "Blue", "Yellow", "Pink"}
fmt.Println("Original Slice:", colors) // [Red Green Blue Yellow Pink]

//create a slice with make function
numbers := make([]int, 5, 10) // Create a slice with capacity of 10 and length of 5
fmt.Println("Slice with make function:", numbers) // [0 0 0 0 0 0 0 0 0 0]

// append elements to the slice
new_colors:= append (colors,"Black","White")
fmt.Println("Appended Slice:", new_colors) // [Red Green Blue Yellow Pink Black White]

new_numbers:= append (numbers,1,2,3,4,5)
fmt.Println("Appended Slice:", new_numbers) // [0 0 0 0 0 0 0 0 0 0 1 2 3 4 5]
fmt.Println("Length of new_numbers:", len(new_numbers)) // 15
fmt.Println("Capacity of new_numbers:", cap(new_numbers)) // 20

//copy(dest,src)

name := []string{"John", "Doe", "Steve", "Smith"}//src
copy_name := make([]string, len(name)) //dst
// name2 := make([]string,len(copy_name))//dst
name2  := make([]string, 3)

copy(copy_name,name)//copy elements from src to dst
copy(name2,name)//copy 3 elements from src to dst

fmt.Println("Original Slice:", name) // [John Doe Steve Smith]
fmt.Println("Copied Slice:", copy_name) // [John Doe Steve Smith]
fmt.Println("copied3 Slice:", name2) // [John Doe Steve]
}