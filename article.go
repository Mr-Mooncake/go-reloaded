package main

import (
	"strings"
	"unicode"
)

func fixArticles(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		if !strings.EqualFold(words[i], "a") || !startsWithVowelOrH(words[i+1]) {
			continue
		}
		if words[i] == "A" {
			words[i] = "An"
		} else {
			words[i] = "an"
		}
	}

	return strings.Join(words, " ")
}

func startsWithVowelOrH(word string) bool {
	for _, r := range word {
		if !unicode.IsLetter(r) {
			continue
		}
		switch unicode.ToLower(r) {
		case 'a', 'e', 'i', 'o', 'u', 'h':
			return true
		}
		return false
	}
	return false
}
