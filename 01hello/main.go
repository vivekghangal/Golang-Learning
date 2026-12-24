package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	website := "Welcome to user input"
	fmt.Println("welcome")

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter The Rating For Our Pizzaa:")

	// comma ok // err ok

	input, _ := reader.ReadString('\n')
	fmt.Println("Thanks for rating, ", input)
}
