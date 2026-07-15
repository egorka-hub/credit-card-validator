package main

import (
	"fmt"
	"strings"
)

type Bank struct {
	Name   string
	Prefix string
}

func DetectBank(cardNumber string, banks []Bank) *Bank {

	if cardNumber == "" {
		return nil
	}

	for i, bank := range banks {
		if strings.HasPrefix(cardNumber, bank.Prefix) {
			return &banks[i]
		}
	}

	return nil

}

func LuhnCheck(cardNumber string) bool {

	sum := 0
	double := false

	if cardNumber == "" {
		return false
	}

	for i := len(cardNumber) - 1; i >= 0; i-- {

		if cardNumber[i] < '0' || cardNumber[i] > '9' {
			return false
		}

		digit := int(cardNumber[i] - '0')

		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}

		}
		sum += digit
		double = !double

	}
	return sum%10 == 0

}

func main() {
	banks := []Bank{
		{Name: "Lunar Bank", Prefix: "4000"},
		{Name: "Mars Credit Union", Prefix: "5000"},
		{Name: "Venus Express", Prefix: "6000"},
	}

	cardNumber := "4000123456789017"

	fmt.Println("Валиден по Луне:", LuhnCheck(cardNumber))

	bank := DetectBank(cardNumber, banks)

	if bank == nil {
		fmt.Println("Банк: не определён")
	} else {
		fmt.Println("Банк:", bank.Name)
	}

}
