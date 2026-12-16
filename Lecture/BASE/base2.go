//go:build ignore

package main

import "fmt"

func main(){
	var username string = "kirito"
	var password string = "884026478"
	fmt.Println("Authentication is", username+":"+password)

	var number1 int = -6 //can be stored in positive or negative
	var number2 uint = 7 //can only be positive
	fmt.Println(number1+int(number2))

	//byte - alias for uint8 - represents 8 bytes of binary stored
	//rune - alias for int32 - represents 32 bytes of binary stored

	//initialise types below
	var number int //contains default 0
	var decimal float64 //contains default 0.000
	var anyoftwo bool //contains default false
	var name string //conatins default ""

	fmt.Printf(
		"%v %f %v %T %q\n",
		number,
		decimal,
		anyoftwo,
		name,
		name,
		//%v: Prints any value in its default format (works for strings, ints, booleans, structs, etc.).
		//%f: Prints a floating-point number as a decimal (e.g., 3.140000).
		//%v: Prints a second value in its default format.
		//%q: Prints a double-quoted string (or single-quoted rune) with special characters safely escaped (e.g., "hello").
		//\n: Moves the cursor to a new line at the end (since Printf does not add a newline automatically like Println does).
		//%T: Prints the type of the said value
	)

}