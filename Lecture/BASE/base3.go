//go:build ignore

package main

import "fmt"

func main(){
	name:="kirito"//automatically declares and identifies to be a string without declaring the long way
	fmt.Println(name)

	displaynum, displayname := 19, "kirito"
	fmt.Println(displayname,"-",displaynum)

	temperatureFloat:= 32.268
	temperatureInt:= int64(temperatureFloat)
	fmt.Println(temperatureInt) 

	const namecharacter = "kirito"
	const surname = "kirigaya"
	const fullname = namecharacter+" "+surname
	fmt.Println(namecharacter, surname)
	fmt.Println(fullname)
}