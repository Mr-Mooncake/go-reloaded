package main

import (
	"regexp"
	"strings"
)

var (
	spaceBeforePunct  = regexp.MustCompile(`\s+([.,!?:;])`)
	missingSpaceAfter = regexp.MustCompile(`([.,!?:;])([^\s.,!?:;'])`)
)

func fixPunctuation(text string) string {
	text = spaceBeforePunct.ReplaceAllString(text, "$1")
	text = missingSpaceAfter.ReplaceAllString(text, "$1 $2")
	return strings.TrimSpace(text)
}
