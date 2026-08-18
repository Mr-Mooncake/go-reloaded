package main

import "strings"

func fixApostrophes(text string) string {
	words := strings.Fields(text)

	// Find all standalone apostrophes.
	standalone := []int{}

	for i, word := range words {
		if word == "'" {
			standalone = append(standalone, i)
		}
	}

	// If there are no pairs, remove all standalone apostrophes.
	if len(standalone) < 2 {
		result := []string{}

		for _, word := range words {
			if word != "'" {
				result = append(result, word)
			}
		}

		return strings.Join(result, " ")
	}

	result := []string{}
	inQuote := false

	for i := 0; i < len(words); i++ {
		word := words[i]

		if word != "'" {
			result = append(result, word)
			continue
		}

		if !inQuote {
			// Opening apostrophe.
			inQuote = true

			if i+1 < len(words) {
				words[i+1] = "'" + words[i+1]
			}

			continue
		}

		// Closing apostrophe.
		inQuote = false

		if len(result) > 0 {
			result[len(result)-1] += "'"
		}
	}

	return strings.Join(result, " ")
}
