package main

import "strings"

func fixApostrophes(text string) string {
	words := strings.Fields(text)

	result := []string{}

	for _, word := range words {
		// Remove standalone apostrophes.
		if word == "'" {
			continue
		}

		// Keep everything else, including contractions.
		result = append(result, word)
	}

	return strings.Join(result, " ")
}
