package main

import "strings"

func fixApostrophes(text string) string {
	words := strings.Fields(text)

	inApostrophe := false

	for i := 0; i < len(words); i++ {
		if words[i] == "'" {
			if !inApostrophe {
				// Opening apostrophe
				inApostrophe = true

				if i+1 < len(words) {
					words[i+1] = "'" + words[i+1]
					words[i] = ""
				}
			} else {
				// Closing apostrophe
				inApostrophe = false

				if i > 0 {
					words[i-1] = words[i-1] + "'"
					words[i] = ""
				}
			}
		}
	}

	result := []string{}

	for _, word := range words {
		if word != "" {
			result = append(result, word)
		}
	}

	return strings.Join(result, " ")
}
