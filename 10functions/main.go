package main

import "fmt"

// We can't create a function inside another function
func main() {
	fmt.Println("Working wiht functions")

	joined()

	dev()

	result := adder(20, 30)
	fmt.Println("Result of the function is :",result)

	stories := superAddn(6, 5, 6, 3)
	fmt.Println("Result of the super function is :",stories)
}

func joined() {
	fmt.Println("Welcome to the team")
}

func dev() {
	fmt.Println("You can start working on the Project")
}

// Simple addition function
func adder(val1 int, val2 int) int {
	return val1 + val2
}

// Function with multiple values
func superAddn(values ...int) int{
	total :=0;
	
	for v := range values{
		total += v;
	}
	
	return total
}