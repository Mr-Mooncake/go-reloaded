package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func convertBin(text string) (string, error) {
	words := strings.Fields(text)

	invalidBinCommand := regexp.MustCompile(`^\(bin,`)
	binCommand := regexp.MustCompile(`^\(bin\)`)

	for i := 0; i < len(words); i++ {

		if invalidBinCommand.MatchString(words[i]) {
			return "", fmt.Errorf("invalid bin command: %s", words[i])
		}

		if binCommand.MatchString(words[i]) {

			if i == 0 {
				return "", fmt.Errorf("invalid bin command: no number before (bin)")
			}

			number := words[i-1]

			value, err := strconv.ParseInt(number, 2, 64)
			if err != nil {
				return "", fmt.Errorf("invalid binary number %q", number)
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

	return strings.Join(result, " "), nil
}
