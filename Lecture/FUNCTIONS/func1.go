package main

import "fmt"

func main()  {
	fmt.Println(concat("hello", " world"))
	fmt.Println(concat("my name is", " kirito"))
	fmt.Println(concat("what are", " you doing?"))
}

func concat(s1 string, s2 string) string {
	return s1+s2
}