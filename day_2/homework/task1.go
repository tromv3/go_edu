package main

import "fmt"

func main() {
	var nums [5]int

	fmt.Print("Enter 5 numbers: ")
	for i := 0; i < 5; i++ {
		fmt.Scan(&nums[i])
	}

	ascending := true
	descending := true
	weakAsc := true
	weakDesc := true
	constant := true

	for i := 0; i < len(nums)-1; i++ {
		a, b := nums[i], nums[i+1]

		if a < b {
			descending = false
			weakDesc = false
			constant = false
		} else if a > b {
			ascending = false
			weakAsc = false
			constant = false
		} else {
			ascending = false
			descending = false
		}
	}

	switch {
	case constant:
		fmt.Println("CONSTANT")
	case ascending:
		fmt.Println("ASCENDING")
	case weakAsc:
		fmt.Println("WEAKLY ASCENDING")
	case descending:
		fmt.Println("DESCENDING")
	case weakDesc:
		fmt.Println("WEAKLY DESCENDING")
	default:
		fmt.Println("RANDOM")
	}
}
