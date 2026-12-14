package main

import "fmt"

func main() {
	var exams [4]int

	fmt.Print("Enter 4 grades with space: ")
	fmt.Scan(&exams[0], &exams[1], &exams[2], &exams[3])

	sum1 := 0
	for i := 0; i < len(exams); i++ {
		sum1 += exams[i]
	}

	fmt.Println("Sum:", sum1)

	// or

	sum2 := 0

	for i := 1; i <= 4; i++ {
		var grade int
		fmt.Printf("Enter grade №%d: ", i)
		fmt.Scan(&grade)
		sum2 += grade
	}

	fmt.Println("Sum:", sum2)


}
