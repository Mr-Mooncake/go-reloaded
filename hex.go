package main

import (
	"strconv"
	"strings"
)

func convertHex(text string) string {
	words := strings.Fields(text)

	for i := 1; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(hex)") {
			number := words[i-1]

			value, err := strconv.ParseInt(number, 16, 64)
			if err != nil {
				continue
			}

			words[i-1] = strconv.FormatInt(value, 10)

			// Keep punctuation after (hex)
			words[i] = strings.TrimPrefix(words[i], "(hex)")
		}
	}

	return strings.Join(words, " ")
}
