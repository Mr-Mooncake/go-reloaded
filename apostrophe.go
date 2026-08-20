package main

import "strings"

func fixApostrophes(text string) string {
	words := strings.Fields(text)

	result := []string{}
	inApostrophe := false
	start := -1

	for i, word := range words {
		if word == "'" {
			if !inApostrophe {
				inApostrophe = true
				start = len(result)
			} else {
				inApostrophe = false

				if start < len(result) {
					result[start] = "'" + result[start]
					result[len(result)-1] += "'"
				}
			}

			continue
		}

		result = append(result, word)

		_ = i
	}

	return strings.Join(result, " ")
}
