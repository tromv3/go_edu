package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func decodeCode(code string) string {

	codeToChar := make(map[string]string)

	for i := 0; i <= 26; i++ {
		key := fmt.Sprintf("%02d", i)
		if i < 26 {
			codeToChar[key] = string(rune('a' + i))
		} else {
			codeToChar[key] = " "
		}
	}

	var result string

	for i := 0; i < len(code); i += 2 {
		pair := code[i : i+2]
		if ch, ok := codeToChar[pair]; ok {
			result += ch
		} else {
			result += "?"
		}
	}

	return result
}

func stringToCode(text string) string {

	charToCode := make(map[string]string)

	for i := 0; i <= 26; i++ {
		value := fmt.Sprintf("%02d", i)
		if i < 26 {
			charToCode[string(rune('a'+i))] = value
		} else {
			charToCode[" "] = value
		}
	}

	var result string

	for _, ch := range text {
		s := string(ch)
		if code, ok := charToCode[s]; ok {
			result += code
		} else {
			return ""
		}
	}

	return result
}

func main() {
	input := bufio.NewScanner(os.Stdin)

	fmt.Print("Enter string: ")
	if input.Scan() {
		line := input.Text()
		line = strings.TrimSpace(line)

		decoded := decodeCode(line)
		fmt.Println("Decode:", decoded)

		encoded := stringToCode(decoded)
		fmt.Println("Reverse encode:", encoded)

		if encoded == line {
			fmt.Println("Perfect!")
		} else if encoded == "" {
			fmt.Println("ERORR: Invalid Symbol")
		}

	} else {
		fmt.Println("ERROR: Scan stdin")
	}
}
