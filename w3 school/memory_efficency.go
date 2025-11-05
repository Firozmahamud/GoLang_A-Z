// memory efficency 
// copy()
// copy(destination, source)

package main
import "fmt"

func main() {
	// create a slice
	src := []int{1, 2, 3, 4, 5}
    dst := make([]int, len(src)) // Create a slice with the same length as src

    copy(dst, src) // Copy elements from src to dst

    fmt.Println("Original Slice:", src) // [1, 2, 3, 4, 5]
    fmt.Println("Copied Slice:", dst)   // [1, 2, 3, 4, 5]
}