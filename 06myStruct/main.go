package main

import "fmt"

func main() {
	fmt.Println("Let's work with Structs!");
  abhishek := User{"Abhishek", "abhi@gmail.com", true, 20}
	
	fmt.Println(abhishek);
	fmt.Printf("The type of abhishek is %T\n", abhishek)
	
	// For getting complete details in an order
	fmt.Printf("The values of abhishek is %+v\n", abhishek)

	// For getting only the values
	fmt.Printf("The values of abhishek is %v\n", abhishek)
	fmt.Printf("The name is %v and email is %v\n", abhishek.Name, abhishek.Email)
	
	

}



// Syntax (Similar to Class that's why the first letter is capital)
type User struct {
	Name string 
	Email string 
	Status bool 
	Age int
}