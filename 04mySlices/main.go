package main

import (
	"fmt"
	"sort"
)

func main() {

	fmt.Println("Let's work with the slices")
	// Array needs size
	var personList = [3]string{"Abhishek", "Naresh", "Irfan"};
	fmt.Println(personList);

	// In slices we don't to initialise with size
	var employeeList = []string{ "Abhishek", "Naresh", "Irfan"};
	fmt.Printf("Type of employee is %T\n", employeeList);

	employeeList = append(employeeList, "Ashwin", "Shilpa", "7hng")
	fmt.Println(employeeList);
	fmt.Println(employeeList[1:3]);


	// Memory Allocation
	skillLevel := make([]int, 3);

	skillLevel[0] = 95;
	skillLevel[1] = 85;
	skillLevel[2] = 75;
  // skillLevel[3] = 65; Will throw bec mem limit will exceed
	skillLevel = append(skillLevel, 90);

	fmt.Println(skillLevel);

	// Bool return type
	fmt.Println(sort.IntsAreSorted(skillLevel));
	sort.Ints(skillLevel) // Sorts the slice in ascending order
	fmt.Println(skillLevel);


	// Removing an element
	fmt.Println(employeeList);
	var rem int =2;
	// we need to use ... in the second para
	fmt.Println(append(employeeList[:rem], employeeList[rem+1:]...));

	// delete(employeeList, rem)
	// fmt.Println(employeeList)


}