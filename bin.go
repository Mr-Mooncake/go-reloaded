package main

import (
	"regexp"
	"strconv"
	"strings"
)

func convertBin(text string) string {
	words := strings.Fields(text)

	binCommand := regexp.MustCompile(`^\(bin\)`)

	for i := 1; i < len(words); i++ {
		if binCommand.MatchString(words[i]) {
			number := words[i-1]

			value, err := strconv.ParseInt(number, 2, 64)
			if err != nil {
				continue
			}

			words[i-1] = strconv.FormatInt(value, 10)

			remaining := binCommand.ReplaceAllString(words[i], "")

			words[i] = remaining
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
