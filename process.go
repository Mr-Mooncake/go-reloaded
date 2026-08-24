package main

import (
	"fmt"
	"strings"
)

const maxWordCount = 2000

func Process(text string) (string, error) {
	text, err := normalizeCommands(text)
	if err != nil {
		return "", err
	}

	words, err := convertNumbers(strings.Fields(text))
	if err != nil {
		return "", err
	}

	words, err = convertCase(words)
	if err != nil {
		return "", err
	}

	text = strings.Join(words, " ")
	text = fixPunctuation(text)

	text, err = fixApostrophes(text)
	if err != nil {
		return "", err
	}
	text = fixArticles(text)

	finalWordCount := len(strings.Fields(text))
	if finalWordCount > maxWordCount {
		return "", fmt.Errorf("output exceeds word limit: %d words (max %d allowed)", finalWordCount, maxWordCount)
	}

	return text, nil
}
