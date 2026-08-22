package main

import "strings"

func fixApostrophes(text string) string {
	words := strings.Fields(text)

	result := []string{}
	inQuotes := false
	start := -1

	for _, word := range words {
		if word == "'" {
			if !inQuotes {
				// Opening apostrophe
				inQuotes = true
				start = len(result)
			} else {
				// Closing apostrophe
				inQuotes = false

				if start < len(result) {
					result[start] = "'" + result[start]
					result[len(result)-1] += "'"
				}
			}
			continue
		}

		result = append(result, word)
	}

	return strings.Join(result, " ")
}
