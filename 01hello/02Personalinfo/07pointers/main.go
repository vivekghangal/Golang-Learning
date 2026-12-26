package main

import "fmt"

func main() {
	fmt.Println("Welcome to class on Pointers")

	//var ptr *int

	//fmt.Println("Value Of Pointer is", ptr)

	myNumber := 23

	var ptr = &myNumber

	fmt.Println("Value of actual Pointer Is", ptr)
	fmt.Println("Value of actual Pointer is", *ptr)

	*ptr = *ptr + 2
	fmt.Println("New value is:", myNumber)

}
