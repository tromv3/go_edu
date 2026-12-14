package main

import "fmt"

func main() {
	var number int
	fmt.Print("Enter a number: ")
	fmt.Scan(&number)
	if number < 100 || number > 999 {
		fmt.Println("Number ERROR: 100-999")
		return
	}
	first_number := number/100
	second_number := number/10%10
	last_number := number%10

	fmt.Printf("%d%d%d\n", last_number, second_number, first_number)
}
