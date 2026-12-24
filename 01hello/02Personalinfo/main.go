package main

import "fmt"

const LoginToken string = "ghkkdkhf" //public

func main() {

	var isLoggedIn string = "hitesh"
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of Type: %T \n", isLoggedIn)

	var smallFloat float64 = 255.4524624
	fmt.Println(smallFloat)
	fmt.Printf("variable is of type %T \n", smallFloat)

	//default values and some aliases

	var anothervariable int
	fmt.Println(anothervariable)
	fmt.Printf("variable is of type %T \n", anothervariable)

	var website = "Learncodeonline.in"
	fmt.Println(website)

	// no var style

	numberOfUser := 30000
	fmt.Println(numberOfUser)

	fmt.Println(LoginToken)
	fmt.Printf("variable is of type %T \n", LoginToken)
}
