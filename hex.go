package main

import (
	"strconv"
	"strings"
)

func convertHex(text string) string {
	words := strings.Fields(text)

	for i := 1; i < len(words); i++ {
		if words[i] == "(hex)" {
			number := words[i-1]

			value, err := strconv.ParseInt(number, 16, 64)
			if err != nil {
				continue
			}

			words[i-1] = strconv.FormatInt(value, 10)
			words[i] = ""
		}
	}

	return strings.Join(words, " ")
}
