package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func convertHex(text string) (string, error) {
	words := strings.Fields(text)

	invalidHexCommand := regexp.MustCompile(`^\(hex,`)
	hexCommand := regexp.MustCompile(`^\(hex\)`)

	result := []string{}

	for i := 0; i < len(words); i++ {

		if invalidHexCommand.MatchString(words[i]) {
			return "", fmt.Errorf("invalid hex command: %s", words[i])
		}

		if hexCommand.MatchString(words[i]) {

			if i == 0 {
				return "", fmt.Errorf("invalid hex command: no number before (hex)")
			}

			number := words[i-1]

			value, err := strconv.ParseInt(number, 16, 64)
			if err != nil {
				return "", fmt.Errorf("invalid hexadecimal number %q", number)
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

	return strings.Join(result, " "), nil
}
