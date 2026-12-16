package main

import "fmt"

func main() {
	name := "Amit"
	age := 19
	isLearningGo := true

	fmt.Println("Hello,", name)
	fmt.Printf("Age: %d | Learning Go: %t\n", age, isLearningGo)

	for i := 1; i <= 3; i++ {
		fmt.Println("Step", i)
	}
}