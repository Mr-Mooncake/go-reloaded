package main

import (
	"regexp"
	"strings"
)

func fixApostrophes(text string) string {
	// Find text surrounded by standalone apostrophes.
	re := regexp.MustCompile(`'\s+([^']*?)\s+'`)

	// Remove the spaces immediately inside the apostrophes.
	text = re.ReplaceAllString(text, "'$1'")

	// Handle apostrophes that are separated from a word.
	reOpen := regexp.MustCompile(`(^|\s)'\s+`)
	text = reOpen.ReplaceAllString(text, "$1'")

	reClose := regexp.MustCompile(`\s+'(\s|$)`)
	text = reClose.ReplaceAllString(text, "'$1")

	return strings.Join(strings.Fields(text), " ")
}
