package main

import "fmt"

func main() {
	var word, long_word string
	maxLen := 0

	fmt.Print("Enter 5 words: ")

	for i := 0; i < 5; i++ {
		fmt.Scan(&word)

		count := 0
		// fmt.Println(len(word))
		for range word {
			count++
		}

		if count > maxLen {
			maxLen = count
			long_word = word
		}
	}

	fmt.Printf("%s, %d\n", long_word, maxLen)
}
