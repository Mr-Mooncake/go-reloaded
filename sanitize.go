package main

import (
	"errors"
	"regexp"
	"strings"
)

func sanitizeText(text string) (string, error) {
	var err error

	// Step 1: clean excessive parentheses.
	text = sanitizeParentheses(text)

	// Step 2: clean valid case commands.
	text, err = sanitizeCaseCommands(text)
	if err != nil {
		return "", err
	}

	// Step 3: handle apostrophes.
	text, err = sanitizeApostrophes(text)
	if err != nil {
		return "", err
	}

	return text, nil
}

func sanitizeCaseCommands(text string) (string, error) {

	// These are valid commands.
	validCommands := regexp.MustCompile(
		`\((up|low|cap)(,\s*[0-9]+)?\)`,
	)

	// Look for anything that looks like a case command
	// but isn't a valid command.
	possibleCommands := regexp.MustCompile(
		`\((up|low|cap)[^)]*\)?`,
	)

	matches := possibleCommands.FindAllString(text, -1)

	for _, match := range matches {
		if !validCommands.MatchString(match) {
			return "", errors.New("invalid or incomplete case command: " + match)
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

	// Every standalone apostrophe must have a pair.
	if standaloneCount%2 != 0 {
		return text, errors.New("unmatched standalone apostrophe")
	}

	return text, nil
}

func sanitizeParentheses(text string) string {
	for {
		oldText := text

		// Reduce excessive closing parentheses.
		text = strings.ReplaceAll(text, "))))", ")")
		text = strings.ReplaceAll(text, ")))", ")")
		text = strings.ReplaceAll(text, "))", ")")

		// Reduce excessive opening parentheses.
		text = strings.ReplaceAll(text, "((((", "(")
		text = strings.ReplaceAll(text, "(((", "(")
		text = strings.ReplaceAll(text, "((", "(")

		if text == oldText {
			break
		}
	}

	return text
}
