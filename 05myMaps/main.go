package main

import (
	"fmt"
)
func main(){
	fmt.Println("Let's play with Maps");

	employee := make(map[string]int);

	employee["Abhishek"] = 20;
	employee["Naresh"] = 23;
	employee["Irfan"] = 27;
	

	fmt.Println(employee);
	fmt.Printf("The type of employee is %T\n", employee);

	fmt.Println(employee["Naresh"])


	for key, val := range employee{
		fmt.Printf("The val for %v is %v\n", key, val);
	}
	
	delete(employee, "Abhishek")
	fmt.Println(employee)


}