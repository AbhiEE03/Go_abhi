package main

import "fmt"

func main() {
	fmt.Println("Let's work with Structs!");
  abishek := User{
		Name: "Abhishek",
		Email: "[EMAIL_ADDRESS]",
		Status: true,
		Age: 20,
	}
	
	fmt.Println(abishek);
	fmt.Printf("The type of abishek is %T\n", abishek)
	fmt.Printf("The values of abishek is %+v\n", abishek)

}



// Syntax (Similar to Class that's why the first letter is capital)
type User struct {
	Name string 
	Email string 
	Status bool 
	Age int
}