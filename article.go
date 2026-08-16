package main

import (
	"strings"
	"unicode"
)

func fixArticles(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		if strings.EqualFold(words[i], "a") {
			nextWord := words[i+1]

			if startsWithVowelOrH(nextWord) {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}

	return strings.Join(words, " ")
}

func startsWithVowelOrH(word string) bool {
	runes := []rune(word)

	if len(runes) == 0 {
		return false
	}

	first := unicode.ToLower(runes[0])

	switch first {
	case 'a', 'e', 'i', 'o', 'u', 'h':
		return true
	}

	return false
}
