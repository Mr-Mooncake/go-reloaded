package main

import (
	"strconv"
	"strings"
)

func convertBin(text string) string {
	words := strings.Fields(text)

	for i := 1; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(bin)") {
			number := words[i-1]

			value, err := strconv.ParseInt(number, 2, 64)
			if err != nil {
				continue
			}

			words[i-1] = strconv.FormatInt(value, 10)

			words[i] = strings.TrimPrefix(words[i], "(bin)")
		}
	}

	return strings.Join(words, " ")
}
