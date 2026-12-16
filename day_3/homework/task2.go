package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	minLength = 8
	maxLength = 15
)

const maxAttempt = 5

const (
	digits    = "0123456789"
	lowercase = "abcdefghijklmnopqrstuvwxyz"
	uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	special   = "_!@#$%^&"
)

func checkPassword(pass string) (bool, string) {

	if len(pass) < minLength {
		return false, fmt.Sprintf(
			"password is too short: minimum %d characters. You entered %d",
			minLength, len(pass),
		)
	}
	if len(pass) > maxLength {
		return false, fmt.Sprintf(
			"password is too long: maximum %d characters. You entered %d",
			maxLength, len(pass),
		)
	}

	hasDigit := false
	hasLower := false
	hasUpper := false
	hasSpecial := false

	var badChars string

	for _, ch := range pass {
		c := string(ch)
		switch {
		case strings.ContainsRune(digits, ch):
			hasDigit = true
		case strings.ContainsRune(lowercase, ch):
			hasLower = true
		case strings.ContainsRune(uppercase, ch):
			hasUpper = true
		case strings.ContainsRune(special, ch):
			hasSpecial = true
		default:
			badChars += c
		}
	}

	if badChars != "" {
		return false, fmt.Sprintf(
			"invalid characters found: %q. Allowed: digits, Latin letters (%s), and special symbols %s",
			badChars, lowercase+uppercase, special,
		)
	}

	var missingMsg string
	first := true

	if !hasDigit {
		missingMsg += "a digit"
		first = false
	}

	if !hasLower {
		if !first {
			missingMsg += ", "
		}
		missingMsg += "a lowercase letter"
		first = false
	}

	if !hasUpper {
		if !first {
			missingMsg += ", "
		}
		missingMsg += "an uppercase letter"
		first = false
	}

	if !hasSpecial {
		if !first {
			missingMsg += ", "
		}
		missingMsg += "a special symbol"
		first = false
	}

	if missingMsg != "" {
		return false, "missing character types: " + missingMsg
	}

	return true, ""
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for attempt := 1; attempt <= maxAttempt; attempt++ {
		fmt.Printf("Attempt %d. Enter password: ", attempt)

		if !scanner.Scan() {
			fmt.Println("ERROR: Input")
			return
		}

		pass := strings.TrimSpace(scanner.Text())

		ok, reason := checkPassword(pass)
		if ok {
			fmt.Println("Password is correct!")
			return
		}

		fmt.Printf("Password rejected: %s\n", reason)
	}

	fmt.Println("ERROR: Max attempts!")
}
