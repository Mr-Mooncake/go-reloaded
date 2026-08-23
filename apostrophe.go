package main

import (
	"regexp"
)

var standaloneApostrophe = regexp.MustCompile(`(^|[^\p{L}])'([^\p{L}]|$)`)

var quotedSpan = regexp.MustCompile(`(^|\s)'\s*(.*?)\s*'([.,!?:;]|\s|$)`)

func fixApostrophes(text string) string {
	text = quotedSpan.ReplaceAllString(text, "$1'$2'$3")
	return text
}
