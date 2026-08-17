package main

import (
	"strconv"
	"strings"
	"unicode"
)

func convertCase(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {

		if words[i] == "(up," && i+1 < len(words) {
			number := getNumber(words[i+1])
			applyCase(words, i, number, "up")

			words[i] = ""
			words[i+1] = ""
			i++
			continue
		}

		if words[i] == "(low," && i+1 < len(words) {
			number := getNumber(words[i+1])
			applyCase(words, i, number, "low")

			words[i] = ""
			words[i+1] = ""
			i++
			continue
		}

		if words[i] == "(cap," && i+1 < len(words) {
			number := getNumber(words[i+1])
			applyCase(words, i, number, "cap")

			words[i] = ""
			words[i+1] = ""
			i++
			continue
		}

		if words[i] == "(up)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1])
			words[i] = ""
			continue
		}

		if words[i] == "(low)" && i > 0 {
			words[i-1] = strings.ToLower(words[i-1])
			words[i] = ""
			continue
		}

		if words[i] == "(cap)" && i > 0 {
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

	return strings.Join(result, " ")
}

func getNumber(word string) int {
	word = strings.TrimSpace(word)
	word = strings.Trim(word, ")")

	number, err := strconv.Atoi(word)
	if err != nil {
		return 0
	}

	return number
}

func applyCase(words []string, position int, number int, mode string) {
	start := position - number

	if start < 0 {
		start = 0
	}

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
