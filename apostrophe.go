package main

import (
	"fmt"
	"regexp"
	"strings"
)

var contractionApostropheRe = regexp.MustCompile(`([a-zA-Z])'([a-zA-Z])`)

const apostrophePlaceholder = "\x00"

var pairQuoteRe = regexp.MustCompile(`'\s*(.*?)\s*'([a-zA-Z0-9]*)`)

func fixApostrophes(text string) (string, error) {
	text = contractionApostropheRe.ReplaceAllString(text, "${1}"+apostrophePlaceholder+"${2}")

	if strings.Count(text, "'")%2 != 0 {
		return "", fmt.Errorf("standalone apostrophe or invalid format")
	}

	text = pairQuoteRe.ReplaceAllStringFunc(text, func(m string) string {
		sub := pairQuoteRe.FindStringSubmatch(m)
		if len(sub) < 3 {
			return m
		}
		inner := strings.TrimSpace(sub[1])
		trailing := sub[2]

		result := "'" + inner + "'"
		if trailing != "" {
			result += " " + trailing
		}
		return result
	})

	text = strings.ReplaceAll(text, apostrophePlaceholder, "'")

	return text, nil
}
