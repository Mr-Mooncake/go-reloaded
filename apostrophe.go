package main

import (
	"regexp"
	"strings"
)

var pairQuoteRe = regexp.MustCompile(`'\s*(.*?)\s*'([a-zA-Z0-9]*)`)

func fixApostrophes(text string) string {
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

	return text
}
