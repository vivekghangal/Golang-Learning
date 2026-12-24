package main

import "fmt"

func main() {

	var name string
	var age int
	var city string
	var goal string

	fmt.Print("enter your name")
	fmt.Scan(&name)

	fmt.Print("enter your age")
	fmt.Scan(&age)

	fmt.Print("enter your city")
	fmt.Scan(&city)

	fmt.Print("enter your goal")
	fmt.Scan(&goal)

	fmt.Println("\n------PERSONAL PROFILE------")
	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("City:", city)
	fmt.Println("Goal:", goal)
}
