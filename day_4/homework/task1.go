package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Address struct {
	index     string
	city      string
	street    string
	house     string
	apartment string
}

type Invoice struct {
	name     string
	quantity int
	fullName string
	phone    string
	address  Address
}

func NewInvoice() Invoice {
	return Invoice{}
}

func isOnlyDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func isOnlyLetters(s string) bool {
	if s == "" {
		return false
	}
	for _, ch := range s {
		isLower := ch >= 'a' && ch <= 'z'
		isUpper := ch >= 'A' && ch <= 'Z'
		isSpaceOrHyphen := ch == ' ' || ch == '-'
		if !isLower && !isUpper && !isSpaceOrHyphen {
			return false
		}
	}
	return true
}

func (inv *Invoice) SetName(name string) (bool, string) {
	if name == "" {
		return false, "name cannot be empty"
	}
	if len(name) > 100 {
		return false, "name is too long: max 100 characters, got " + strconv.Itoa(len(name))
	}
	inv.name = name
	return true, ""
}

func (inv *Invoice) SetQuantity(qty string) (bool, string) {
	if !isOnlyDigits(qty) {
		return false, "quantity must contain digits only"
	}
	n, _ := strconv.Atoi(qty)
	if n <= 0 {
		return false, "quantity must be positive"
	}
	inv.quantity = n
	return true, ""
}

func (inv *Invoice) SetFullName(name string) (bool, string) {
	if !isOnlyLetters(name) {
		return false, "full name must contain letters only"
	}
	inv.fullName = name
	return true, ""
}

func (inv *Invoice) SetPhone(phone string) (bool, string) {
	if len(phone) != 10 || !isOnlyDigits(phone) {
		return false, "phone must contain exactly 10 digits"
	}
	inv.phone = phone
	return true, ""
}

func (inv *Invoice) SetAddress(index, city, street, house, apartment string) (bool, string) {
	if len(index) != 6 || !isOnlyDigits(index) {
		return false, "postal index must contain exactly 6 digits"
	}
	if city == "" {
		return false, "city cannot be empty"
	}
	if street == "" {
		return false, "street cannot be empty"
	}
	if house == "" {
		return false, "house cannot be empty"
	}
	if apartment != "" && !isOnlyDigits(apartment) {
		return false, "apartment must contain digits only"
	}

	inv.address.index = index
	inv.address.city = city
	inv.address.street = street
	inv.address.house = house
	inv.address.apartment = apartment
	return true, ""
}

func (inv *Invoice) Display() {
	result := "=========== INVOICE ===========\n"
	result += "Product:  " + inv.name + "\n"
	result += "Quantity: " + strconv.Itoa(inv.quantity) + "\n"
	result += "Customer: " + inv.fullName + "\n"
	result += "Phone:    " + inv.phone + "\n"
	result += "Address:\n"
	result += "  Index:     " + inv.address.index + "\n"
	result += "  City:      " + inv.address.city + "\n"
	result += "  Street:    " + inv.address.street + "\n"
	result += "  House:     " + inv.address.house + "\n"
	if inv.address.apartment != "" {
		result += "  Apartment: " + inv.address.apartment + "\n"
	} else {
		result += "  Apartment: -\n"
	}
	result += "==============================="
	fmt.Println(result)
}

func ask(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt + ": ")
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	inv := NewInvoice()

	for {
		ok, reason := inv.SetName(ask(scanner, "Product name"))
		if !ok {
			fmt.Println("  ERROR: " + reason)
			continue
		}
		break
	}

	for {
		ok, reason := inv.SetQuantity(ask(scanner, "Quantity"))
		if !ok {
			fmt.Println("  ERROR: " + reason)
			continue
		}
		break
	}

	for {
		ok, reason := inv.SetFullName(ask(scanner, "Full name"))
		if !ok {
			fmt.Println("  ERROR: " + reason)
			continue
		}
		break
	}

	for {
		ok, reason := inv.SetPhone(ask(scanner, "Phone (10 digits)"))
		if !ok {
			fmt.Println("  ERROR: " + reason)
			continue
		}
		break
	}

	for {
		index := ask(scanner, "Postal index (6 digits)")
		city := ask(scanner, "City")
		street := ask(scanner, "Street")
		house := ask(scanner, "House")
		apartment := ask(scanner, "Apartment (digits, can be empty)")

		ok, reason := inv.SetAddress(index, city, street, house, apartment)
		if !ok {
			fmt.Println("  ERROR: " + reason)
			continue
		}
		break
	}
	inv.Display()
}
