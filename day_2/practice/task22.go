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
		if i%5 == 0 {
			fmt.Println(i)
		}
	}
}