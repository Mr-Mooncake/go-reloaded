package main

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
)

func convertCase(text string) (string, error) {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {

		// (up, n)
		if words[i] == "(up," {
			if i+1 >= len(words) {
				return "", errors.New("incomplete (up, n) command")
			}

			number := getNumber(words[i+1])
			if number <= 0 {
				return "", errors.New("invalid number in (up, n)")
			}

			if !validCaseRange(words, i, number) {
				return "", errors.New("not enough valid words for (up, n)")
			}

			applyCase(words, i, number, "up")

			words[i] = ""
			words[i+1] = ""
			i++
			continue
		}

		// (low, n)
		if words[i] == "(low," {
			if i+1 >= len(words) {
				return "", errors.New("incomplete (low, n) command")
			}

			number := getNumber(words[i+1])
			if number <= 0 {
				return "", errors.New("invalid number in (low, n)")
			}

			if !validCaseRange(words, i, number) {
				return "", errors.New("not enough valid words for (low, n)")
			}

			applyCase(words, i, number, "low")

			words[i] = ""
			words[i+1] = ""
			i++
			continue
		}

		// (cap, n)
		if words[i] == "(cap," {
			if i+1 >= len(words) {
				return "", errors.New("incomplete (cap, n) command")
			}

			number := getNumber(words[i+1])
			if number <= 0 {
				return "", errors.New("invalid number in (cap, n)")
			}

			if !validCaseRange(words, i, number) {
				return "", errors.New("not enough valid words for (cap, n)")
			}

			applyCase(words, i, number, "cap")

			words[i] = ""
			words[i+1] = ""
			i++
			continue
		}

		// (up)
		if words[i] == "(up)" {
			if i == 0 || !isValidCaseTarget(words[i-1]) {
				return "", errors.New("cannot apply (up): no valid word before command")
			}

			words[i-1] = strings.ToUpper(words[i-1])
			words[i] = ""
			continue
		}

		// (low)
		if words[i] == "(low)" {
			if i == 0 || !isValidCaseTarget(words[i-1]) {
				return "", errors.New("cannot apply (low): no valid word before command")
			}

			words[i-1] = strings.ToLower(words[i-1])
			words[i] = ""
			continue
		}

		// (cap)
		if words[i] == "(cap)" {
			if i == 0 || !isValidCaseTarget(words[i-1]) {
				return "", errors.New("cannot apply (cap): no valid word before command")
			}

			words[i-1] = capitalize(words[i-1])
			words[i] = ""
			continue
		}
	}

	result := []string{}

	for _, word := range words {
		if word != "" {
			result = append(result, word)
		}
	}

	return strings.Join(result, " "), nil
}

func isValidCaseTarget(word string) bool {
	for _, r := range word {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return true
		}
	}

	return false
}

func validCaseRange(words []string, position int, number int) bool {
	start := position - number

	if start < 0 {
		return false
	}

	for i := start; i < position; i++ {
		if words[i] == "" || !isValidCaseTarget(words[i]) {
			return false
		}
	}

	return true
}

func getNumber(word string) int {
	word = strings.TrimSpace(word)

	number := ""

	for _, r := range word {
		if r >= '0' && r <= '9' {
			number += string(r)
		} else {
			break
		}
	}

	if number == "" {
		return 0
	}

	value, err := strconv.Atoi(number)
	if err != nil {
		return 0
	}

	return value
}

func applyCase(words []string, position int, number int, mode string) {
	start := position - number

	for i := start; i < position; i++ {
		switch mode {
		case "up":
			words[i] = strings.ToUpper(words[i])

		case "low":
			words[i] = strings.ToLower(words[i])

		case "cap":
			words[i] = capitalize(words[i])
		}
	}
}

func capitalize(word string) string {
	runes := []rune(strings.ToLower(word))

	if len(runes) == 0 {
		return word
	}

	runes[0] = unicode.ToUpper(runes[0])

	return string(runes)
}
