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

}