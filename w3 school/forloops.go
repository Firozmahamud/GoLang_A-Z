package main
import(
	"fmt"
)

func main(){
//print i love golang 10 times
/* for i := 0; i < 10; i++ {	
	if i==5{
		// continue //skip the current iteration
		break// break //exit the loop
	}
		

	fmt.Println(i,"I love Golang")
} */


	// for i:=0;i<10;i++{
	// 	fmt.Println(i)
	// }

	/*var adj = []string{"big","small","tall","short","round","square","clean","dirty","soft","hard"}

	var fruits = []string{"apple","mango","banana","grapes","orange"}

	for i:=0;i<len(adj);i++{
		for j:=0;j<len(fruits);j++{
			fmt.Println(adj[i],fruits[j])
		}
	}
*/
    numbers := []string{"zero", "one", "two"} // Slice storing words for numbers

    for i := 1; i < len(numbers); i++ {
        // fmt.Printf("%d=%s\n", i, numbers[i])
		fmt.Println(i,"=",numbers[i])
    }




	// var adj = [2]string{"big", "tasty"} //array
  
	// var fruits = [3]string{"apple", "orange", "banana"}//array
	
	// for i:=0; i < len(adj); i++ {
	//   for j:=0; j < len(fruits); j++ {
	// 	fmt.Println(adj[i],fruits[j])
	//   }
	// }

}