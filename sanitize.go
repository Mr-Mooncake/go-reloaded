package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

func sanitizeText(text string) (string, error) {
	var err error

	text = sanitizeParentheses(text)

	text, err = sanitizeCaseCommands(text)
	if err != nil {
		return "", err
	}

	text, err = sanitizeApostrophes(text)
	if err != nil {
		return "", err
	}

	text = sanitizeNumberCommands(text)

	return text, nil
}

func sanitizeCaseCommands(text string) (string, error) {
	validCommands := regexp.MustCompile(
		`^\((up|low|cap)(,\s*[0-9]+)?\)$`,
	)

	possibleCommands := regexp.MustCompile(
		`\((up|low|cap)[^)]*\)?`,
	)

	matches := possibleCommands.FindAllString(text, -1)

	for _, match := range matches {
		if !validCommands.MatchString(match) {
			return "", errors.New("invalid or incomplete case command: " + match)
		}
	}

	words := strings.Fields(text)

	for i, word := range words {
		if !validCommands.MatchString(word) {
			continue
		}

		number := 1

		parts := strings.Split(word, ",")

		if len(parts) == 2 {
			numberText := strings.TrimSpace(parts[1])
			numberText = strings.TrimSuffix(numberText, ")")

			n, err := strconv.Atoi(numberText)
			if err != nil {
				return "", errors.New("invalid case command: " + word)
			}

			number = n
		}

		start := i - number

		if start < 0 {
			start = 0
		}

		for j := start; j < i; j++ {
			wordToCheck := strings.TrimLeft(words[j], `"'`)

			if wordToCheck == "" {
				continue
			}

			firstRune := []rune(wordToCheck)[0]

			if unicode.IsDigit(firstRune) {
				return "", fmt.Errorf(
					"cannot apply case command to word starting with a number: %s",
					words[j],
				)
			}
		}
	}

	return text, nil
}

func sanitizeApostrophes(text string) (string, error) {
	words := strings.Fields(text)

	standaloneCount := 0

	for _, word := range words {
		if word == "'" {
			standaloneCount++
		}
	}

	if standaloneCount%2 != 0 {
		return text, errors.New("unmatched standalone apostrophe")
	}

	return text, nil
}

func sanitizeParentheses(text string) string {
	for {
		oldText := text

		text = strings.ReplaceAll(text, "))))", ")")
		text = strings.ReplaceAll(text, ")))", ")")
		text = strings.ReplaceAll(text, "))", ")")

		text = strings.ReplaceAll(text, "((((", "(")
		text = strings.ReplaceAll(text, "(((", "(")
		text = strings.ReplaceAll(text, "((", "(")

		if text == oldText {
			break
		}
	}

	return text
}

func sanitizeNumberCommands(text string) string {

	text = regexp.MustCompile(`,([01]+)\s+\(bin\)`).ReplaceAllString(text, ", $1 (bin)")
	text = regexp.MustCompile(`,([0-9A-Fa-f]+)\s+\(hex\)`).ReplaceAllString(text, ", $1 (hex)")

	return text
}
