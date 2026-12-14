package main

import "fmt"

func main() {
	var number int

	fmt.Print("Enter number: ")
	fmt.Scan(&number)
	if number <= 0 {
		fmt.Println("Number ERROR: number > 0")
		return
	}

	original := number
	sum := 0
	exp := ""
	first_dig := true

	temp := number
	for temp > 0 {
		digit := temp % 10
		sum += digit

		if first_dig {
			exp = fmt.Sprintf("%d", digit)
			first_dig = false
		} else {
			exp = fmt.Sprintf("%d + %s", digit, exp)
		}

		temp /= 10

	}

	fmt.Println(original)
	fmt.Printf("%s = %d\n", exp, sum)

}
