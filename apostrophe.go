package main

import (
	"regexp"
	"strings"
)

func fixApostrophes(text string) string {
	re := regexp.MustCompile(`'\s+([^']*?)\s+'`)

	text = re.ReplaceAllString(text, "'$1'")

	reOpen := regexp.MustCompile(`(^|\s)'\s+`)
	text = reOpen.ReplaceAllString(text, "$1'")

	reClose := regexp.MustCompile(`\s+'(\s|$)`)
	text = reClose.ReplaceAllString(text, "'$1")

	return strings.Join(strings.Fields(text), " ")
}
