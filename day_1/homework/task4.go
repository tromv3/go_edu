package main

import "fmt"

func main() {
	var number int
	fmt.Print("Enter a number: ")
	fmt.Scan(&number)
	if number < 1000 || number > 9999 {
		fmt.Println("Number ERROR: 1000-9999")
		return
	}
	first_number := number/1000
	second_number := number/100%10
	third_number := number/10%10
	last_number := number%10


	if first_number == last_number && second_number == third_number {
		fmt.Printf("%d - palindrom\n", number)
	} else {
		fmt.Printf("%d - not palindrom\n", number)
	}
	

	// without ELSE

	if first_number == last_number && second_number == third_number {
		fmt.Printf("%d - palindrom\n", number)
		return
	}
	fmt.Printf("%d - not palindrom\n", number)

}
