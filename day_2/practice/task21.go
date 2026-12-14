package main

import "fmt"

func main() {
	var a, b int

	fmt.Print("Enter numbers (b > a): ")
	fmt.Scan(&a, &b)
	if b <= a {
		fmt.Println("Numbers ERROR: b < a")
		return
	}

	for i := a + 1; i < b; i++ {
		fmt.Println(i)
	}
}
