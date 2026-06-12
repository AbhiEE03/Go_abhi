package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// We use bufio package to take input from the user
// input mode is os.Stdin
func main() {
	fmt.Println("Please enter the working hour:")
	reader := bufio.NewReader(os.Stdin)


	// when we read using ReadString it includes the whitespace characters like
	// (newline) and gives back input and error msg
	// comma, | Ok syntax
	time, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("You have worked for", time)
	fmt.Printf("That seems to be great dedication \n")

	reqTime, err := strconv.ParseFloat(strings.TrimSpace(time), 64);

	if err != nil {
		fmt.Println(err);
	} else {
		fmt.Printf("You should ideally be working for %f", reqTime+2);
	}
	
	 
}