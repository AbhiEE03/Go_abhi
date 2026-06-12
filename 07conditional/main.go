package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter jersey number: ")
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
		return
	}

	// Parse the string input into an integer
	var jerseyNumber int
	fmt.Sscan(input, &jerseyNumber)

	var msg string

	if jerseyNumber > 7 {
		msg = "Sachin, Rohit, Virat"
	} else if jerseyNumber < 7 {
		msg = "Definitely not Legend"
	} else {
		msg = "It's Thala for a reason"
	}

	fmt.Println(msg);
}
