package main

import "strings"

func sanitizeText(text string) string {
	text = sanitizeCaseCommands(text)
	text = sanitizeApostrophes(text)

	return text
}

func sanitizeCaseCommands(text string) string {
	commands := []string{"up", "low", "cap"}

	for _, command := range commands {
		for strings.Contains(text, "(("+command+"))") {
			text = strings.ReplaceAll(
				text,
				"(("+command+"))",
				"("+command+")",
			)
		}
	}

	return text
}

func sanitizeApostrophes(text string) string {
	words := strings.Fields(text)

	result := []string{}

	for i := 0; i < len(words); i++ {
		if i+1 < len(words) && words[i+1] == "'" {
			if len(result) > 0 {
				result[len(result)-1] += words[i] + "'"
			} else {
				result = append(result, words[i]+"'")
			}

			i++
			continue
		}

		result = append(result, words[i])
	}

	return strings.Join(result, " ")
}
