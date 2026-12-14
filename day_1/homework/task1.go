package main


import "fmt"


func main() {
	const price = 48
	var distance, charge float64

	fmt.Print("Enter distance (50-10000 km): ")
	fmt.Scan(&distance)
	if distance < 50 || distance > 10000 {
		fmt.Println("Distance ERROR: 50-10000 km")
		return
	}
	fmt.Print("Enter charge (5-25 l): ")
	fmt.Scan(&charge)
	if charge < 5 || charge > 25 {
		fmt.Println("Charge ERROR: (5-25 l)")
		return
	}
	cost := (distance / 100) * charge * price
	fmt.Printf("Cost: %.2f rub.\n", cost)
}
