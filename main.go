package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Bank struct {
	Name   string
	Prefix string
}

func loadBankData(path string) ([]Bank, error) {
	var banks []Bank

	file, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			return nil, fmt.Errorf("неверный формат строки: %q", line)
		}

		name := strings.TrimSpace(parts[0])
		prefix := strings.TrimSpace(parts[1])

		banks = append(banks, Bank{Name: name, Prefix: prefix})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return banks, nil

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

func validateInput(cardNumber string) error {

	if len(cardNumber) < 13 || len(cardNumber) > 19 {
		return fmt.Errorf("допустимая длина номера карты: от 13 до 19 цифр")
	}

	for _, digit := range cardNumber {
		if digit < '0' || digit > '9' {
			return fmt.Errorf("недопустимый символ: номер карты должен состоять только из цифр")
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

func getUserInput() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите номер карты (или Enter для выхода): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	input = strings.ReplaceAll(input, " ", "")
	input = strings.ReplaceAll(input, "-", "")

	return input
}

func main() {

	banks, err := loadBankData("banks.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось загрузить банки:", err)
		os.Exit(1)
	}

	fmt.Fprintln(os.Stderr, "Загружено банков:", len(banks))

	for {
		cardNumber := getUserInput()

		if cardNumber == "" {
			fmt.Fprintln(os.Stderr, "До свидания!")
			break
		}

		if err := validateInput(cardNumber); err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка:", err)
			continue
		}

		if !LuhnCheck(cardNumber) {
			fmt.Fprintln(os.Stderr, "Ошибка: номер не прошёл проверку Луна")
			continue
		}

		bank := DetectBank(cardNumber, banks)

		if bank == nil {
			fmt.Println("Банк: не определён")
		} else {
			fmt.Println("Банк:", bank.Name)
		}
	}
}
