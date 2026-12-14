package main

import "fmt"

func main() {
	var number int
	fmt.Print("Number: ")
	fmt.Scan(&number)
	fmt.Println("First number: ", number/100)
	fmt.Println("Second number: ", number/10%10)
	fmt.Println("Last number: ", number%10)
}
