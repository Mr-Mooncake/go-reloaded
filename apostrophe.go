package main

import "strings"

func fixApostrophes(text string) string {
	words := strings.Fields(text)

	result := []string{}

	for _, word := range words {
		if word == "'" {
			continue
		}

		result = append(result, word)
	}

	return strings.Join(result, " ")
}
