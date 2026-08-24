package main

import (
	"regexp"
)

var quotedSpan = regexp.MustCompile(`(^|\s)'\s*(.*?)\s*'([.,!?:;]|\s|$)`)

func fixApostrophes(text string) string {
	return quotedSpan.ReplaceAllString(text, "$1'$2'$3")
}
