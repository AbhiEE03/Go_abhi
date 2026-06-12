package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Welcome to the real world of Projects!");

	presTime := time.Now();
	fmt.Println(presTime);

	fmt.Println(presTime.Format("2006-01-02 15:04:05"));

	creationDate := time.Date(2026, time.June, 20, 10, 10, 10, 0, time.UTC);
	fmt.Println(creationDate);

	fmt.Println(creationDate.Format("2006-01-02 15:04:05"));
	

	
}