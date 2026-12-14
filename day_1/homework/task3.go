package main


import "fmt"

func main() {
	var a, b, c int

	fmt.Print("Enter 3 numbers: ")
	fmt.Scan(&a, &b, &c)

	var min, mid, max int

	if a <= b && a <= c {
		min = a
		if b <= c {
			mid = b
			max = c
		} else {
			mid = c
			max = b
		}

	} else if b <= a && b <= c {
		min = b
		if a <= c {
			mid = a
			max = c
		} else {
			mid = c
			max = a
		}
	} else {
		min = c
		if a <= b {
			mid = a
			max = b
		} else {
			mid = b
			max = a
		}
	}
	fmt.Printf("%d %d %d\n", min, mid, max)
	
	// without ELSE
	if a > b {
		a, b = b, a
	}
	
	if a > c {
		a, c = c, a
	}

	if b > c {
		b, c = c, b
	}
	
	fmt.Printf("%d %d %d\n", a, b, c)
}