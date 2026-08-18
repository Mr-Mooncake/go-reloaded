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

			number, remaining, err := parseNumberCommand(words[i+1])
			if err != nil {
				return "", errors.New("invalid number in (up, n)")
			}

			if number <= 0 {
				return "", errors.New("invalid number in (up, n)")
			}

			if !validCaseRange(words, i, number) {
				return "", errors.New("not enough valid words for (up, n)")
			}

			applyCase(words, i, number, "up")

			words[i] = ""
			words[i+1] = remaining
			i++
			continue
		}

		// (low, n)
		if words[i] == "(low," {
			if i+1 >= len(words) {
				return "", errors.New("incomplete (low, n) command")
			}

			number, remaining, err := parseNumberCommand(words[i+1])
			if err != nil {
				return "", errors.New("invalid number in (low, n)")
			}

			if number <= 0 {
				return "", errors.New("invalid number in (low, n)")
			}

			if !validCaseRange(words, i, number) {
				return "", errors.New("not enough valid words for (low, n)")
			}

			applyCase(words, i, number, "low")

			words[i] = ""
			words[i+1] = remaining
			i++
			continue
		}

		// (cap, n)
		if words[i] == "(cap," {
			if i+1 >= len(words) {
				return "", errors.New("incomplete (cap, n) command")
			}

			number, remaining, err := parseNumberCommand(words[i+1])
			if err != nil {
				return "", errors.New("invalid number in (cap, n)")
			}

			if number <= 0 {
				return "", errors.New("invalid number in (cap, n)")
			}

			if !validCaseRange(words, i, number) {
				return "", errors.New("not enough valid words for (cap, n)")
			}

			applyCase(words, i, number, "cap")

			words[i] = ""
			words[i+1] = remaining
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

	return joinCaseResult(result), nil
}

func joinCaseResult(words []string) string {
	result := ""

	for _, word := range words {
		if word == "" {
			continue
		}

		// Punctuation that should attach to the previous word.
		if strings.HasPrefix(word, "...") {
			result += word
			continue
		}

		if result != "" {
			result += " "
		}

		result += word
	}

	return result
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
	if number <= 0 {
		return false
	}

	start := position - number

	if start < 0 {
		return false
	}

	for i := start; i < position; i++ {
		if !isValidCaseTarget(words[i]) {
			return false
		}
	}

	return true
}

func parseNumberCommand(word string) (int, string, error) {
	word = strings.TrimSpace(word)

	closeIndex := strings.Index(word, ")")

	if closeIndex == -1 {
		return 0, "", errors.New("incomplete case command")
	}

	numberText := strings.TrimSpace(word[:closeIndex])

	number, err := strconv.Atoi(numberText)
	if err != nil {
		return 0, "", errors.New("invalid number")
	}

	remaining := word[closeIndex+1:]

	return number, remaining, nil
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
