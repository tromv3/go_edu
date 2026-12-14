package main

import "fmt"

func main() {
	var s string

	fmt.Print("Enter number: ")
	fmt.Scan(&s)

	sum := 0
	for i := 0; i < len(s); i++ {
		digit := int(s[i] - '0') 

		if digit < 0 || digit > 9 {
			fmt.Println("ERROR")
			return
		}

		sum += digit
	}

	fmt.Println("Sum:", sum)
}
