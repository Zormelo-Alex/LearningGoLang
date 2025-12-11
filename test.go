package main
import "fmt"

func main(){
	// var name string = "Alex"
	// lastname := "Zormelo"
	names := []string{"Alex", "John", "Doe"}

	names = append(names, "Smith")
	fmt.Println(names)

}