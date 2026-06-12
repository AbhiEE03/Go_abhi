package main

import "fmt"

func main() {
	fmt.Println("Loops in GO")

	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

	fmt.Println(days)

	// You won't be using this much
	for d:=0; d<len(days);d++{
		fmt.Println(days[d])
	}

	// More Preferred syntax
	for d := range days {
		fmt.Println("Day", d, "is", days[d])
	}


	// Index, val syntax

	for ind, val := range days {
		// fmt.Println("Index ", ind, "Value ", val)
		fmt.Printf("Index is %v and value is %v\n", ind, val)
	}

	workinghours := 1;

	for workinghours <= 8 {

		if(workinghours == 6){
			fmt.Println("A short break");
			workinghours++;
			continue;
		}
		fmt.Printf("Current Working Hours is %v\n",workinghours);
		workinghours++;

	}
}