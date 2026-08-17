package main

import (
	"strings"
	"unicode"
)

func fixPunctuation(text string) string {
	runes := []rune(text)

	result := []rune{}

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if unicode.IsSpace(r) && i+1 < len(runes) && isPunctuation(runes[i+1]) {
			continue
		}

		if isPunctuation(r) {
			for len(result) > 0 && unicode.IsSpace(result[len(result)-1]) {
				result = result[:len(result)-1]
			}

			result = append(result, r)

			if i+1 < len(runes) &&
				!isPunctuation(runes[i+1]) &&
				!unicode.IsSpace(runes[i+1]) {
				result = append(result, ' ')
			}

			continue
		}

		result = append(result, r)
	}

	return strings.TrimSpace(string(result))
}

func isPunctuation(r rune) bool {
	switch r {
	case '.', ',', '!', '?', ':', ';':
		return true
	}

	return false
}
