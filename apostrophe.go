package main

import (
	"regexp"
	"strings"
)

func fixApostrophes(text string) string {
	text = regexp.MustCompile(`'\s+`).ReplaceAllString(text, "'")

	text = regexp.MustCompile(`\s+'`).ReplaceAllString(text, "'")

	return strings.TrimSpace(text)
}
