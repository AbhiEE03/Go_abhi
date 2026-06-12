package main

import "fmt"

//constant variables and it will be available as public (exported)
const college = "NIT Mizoram" 
// city := "Aizawl"
//Walrus is not allowed outside the function
func main() {

	var name string = "Abhishek"
	const age int = 20
	// fmt.Println("I am %s and my age is %d", name, age);
	fmt.Println("I am ", name, "and my age is", age)
	fmt.Printf("I am %s and my age is %d\n", name, age)

	fmt.Printf("type of age is %T\n", age)

	company := "7HNG" //Walrus is allowed inside the func only
	fmt.Printf("My Current company is %s", company)
}