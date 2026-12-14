package main

import "fmt"

func main() {
	var name string
	var age int

	fmt.Print("What is your name?: ")
	fmt.Scan(&name)
	fmt.Print("How old are you?: ")
	fmt.Scan(&age)
	fmt.Println(name, " ", age-1)
}
