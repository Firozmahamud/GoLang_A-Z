package main
import "fmt"
func main() {
//slice_name:=make([]datatype,length,capacity)
/*slice:=make([]int,5,10)
fmt.Println(slice)//[0 0 0 0 0]
fmt.Println("length:",len(slice))//5
fmt.Println("capacity:",cap(slice))//10

slice=append(slice,1,2,3,4,5)
fmt.Println(slice)//[0 0 0 0 0 1 2 3 4 5]
fmt.Println("length:",len(slice))//10
fmt.Println("capacity:",cap(slice))//10
*/
// Create a slice to store orders dynamically
orders := make([]string, 0, 5) // Empty slice with capacity for 5 orders
fmt.Println("Orders:", orders) // [] (Empty slice)
fmt.Println("Total Orders:", len(orders)) // 0
fmt.Println("Capacity:", cap(orders)) // 5

// Customers place orders
orders = append(orders, "Laptop","Smartphone","Headphones","Mouse", "Keyboard") // Exceeding initial capacity
fmt.Println("New Orders:", orders) // [Laptop]
fmt.Println("Total New Orders:", len(orders)) // 1
fmt.Println("New Capacity:", cap(orders)) // 5
/*
// Customers place orders
orders = append(orders, "Laptop")
orders = append(orders, "Smartphone")
orders = append(orders, "Headphones")

// Print current orders
fmt.Println("Orders:", orders)
fmt.Println("Total Orders:", len(orders))
fmt.Println("Capacity:", cap(orders))

// More orders coming in
orders = append(orders, "Mouse", "Keyboard", "Monitor") // Exceeding initial capacity

fmt.Println("Updated Orders:", orders)
fmt.Println("New Capacity:", cap(orders)) // Capacity increases automatically
*/
}