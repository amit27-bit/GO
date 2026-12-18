package main

import "fmt"

func main(){
	// -> \n - gets the cursor on a new line.....

	//%v - for default representation of any value
	fmt.Printf("i am %v years old\n", 10)

	//%s - for string
	fmt.Printf("i am %s years old\n", "way too many")

	//%d - integer in decimal form - not in binary
	fmt.Printf("i am %d years old\n", 10)

	//%f - makes it decimal
	fmt.Printf("my weight is %f kg\n", 61.638)
	//%.2f - round off to 2 decimal places
	fmt.Printf("my weight is %.2f kg\n", 61.6389542678)

	name:="kirito"
	age:=19
	message:= fmt.Sprintf(   //Sprint saves a message in the variable rather than giving it out as output
		"my name is %s and i am %d years old",
		name,
		age,
	)
	fmt.Println(message)
}