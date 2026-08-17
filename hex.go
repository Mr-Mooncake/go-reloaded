package main

import (
	"strconv"
	"strings"
)

func convertHex(text string) string {
	words := strings.Fields(text)

	result := []string{}

	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(hex)") && i > 0 {
			number := words[i-1]

			value, err := strconv.ParseInt(number, 16, 64)
			if err != nil {
				result = append(result, words[i])
				continue
			}

			// Replace the previous word with its decimal value.
			result[len(result)-1] = strconv.FormatInt(value, 10)

			// Keep anything after (hex), such as punctuation.
			remaining := strings.TrimPrefix(words[i], "(hex)")

			if remaining != "" {
				result = append(result, remaining)
			}

			continue
		}

		result = append(result, words[i])
	}

	return strings.Join(result, " ")
}
