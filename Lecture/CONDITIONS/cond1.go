package main

import "fmt"

func main(){
	person1:= 157
	person2:= 172
	if person1 > person2 {
		fmt.Println("pass1")
	} else if person1 == person2 {
		fmt.Println("re-evaluation")
	} else {
		fmt.Println("pass2")
	}

	//relational and arithmatic operators , same as java

	//or

	email:= "kirito@yahoo.com"
	if length:= len(email); length >= 10 {
		fmt.Println("email is valid")
	}
}