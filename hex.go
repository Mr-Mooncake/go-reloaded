package main

import (
	"regexp"
	"strconv"
	"strings"
)

func convertHex(text string) string {
	words := strings.Fields(text)

	hexCommand := regexp.MustCompile(`^\(hex\)`)

	result := []string{}

	for i := 0; i < len(words); i++ {
		if hexCommand.MatchString(words[i]) && i > 0 {
			number := words[i-1]

			value, err := strconv.ParseInt(number, 16, 64)
			if err != nil {
				result = append(result, words[i])
				continue
			}

			result[len(result)-1] = strconv.FormatInt(value, 10)

			remaining := hexCommand.ReplaceAllString(words[i], "")

			if remaining != "" {
				result = append(result, remaining)
			}

			continue
		}

		result = append(result, words[i])
	}

	return strings.Join(result, " ")
}
