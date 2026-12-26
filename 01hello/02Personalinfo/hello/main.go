package main

import "fmt"

func main() {
	var principal float64
	var rate float64
	var time float64

	fmt.Print("Enter principal amount: ")
	fmt.Scanln(&principal)

	fmt.Print("Enter annual interest rate: ")
	fmt.Scanln(&rate)

	fmt.Print("Enter time in years: ")
	fmt.Scanln(&time)

	interest := (principal * rate * time) / 100

	fmt.Printf("simple interest: ₹%.2f\n", interest)
}
