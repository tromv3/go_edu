package main

import "fmt"

func main() {
	sum := 0

	fmt.Println("Enter numbers (for end enter -1):")

	for {
		var x int
		fmt.Scan(&x)

		if x == -1 {
			break
		}

		sum += x
	}

	fmt.Println("Sum:", sum)
}
