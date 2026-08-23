package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var caseCmdRe = regexp.MustCompile(`^\((up|low|cap)(?:,(-?\d+))?\)$`)

func convertCase(words []string) ([]string, error) {
	out := make([]string, 0, len(words))

	for _, w := range words {
		m := caseCmdRe.FindStringSubmatch(w)
		if m == nil {
			out = append(out, w)
			continue
		}

		mode, count := m[1], 1
		if m[2] != "" {
			count, _ = strconv.Atoi(m[2])
		}

		if count < 1 {
			return nil, fmt.Errorf("invalid count %d in command %s: count must be greater than 0", count, w)
		}

		start := len(out) - count
		if start < 0 {
			return nil, fmt.Errorf("not enough words before %s: requested %d words but only have %d", w, count, len(out))
		}

		for i := start; i < len(out); i++ {
			updatedWord, err := applyCase(out[i], mode)
			if err != nil {
				return nil, err
			}
			out[i] = updatedWord
		}
	}

	return out, nil
}

func applyCase(word, mode string) (string, error) {
	hasLetter := false
	for _, r := range word {
		if unicode.IsLetter(r) {
			hasLetter = true
			break
		}
	}

	if !hasLetter {
		return "", fmt.Errorf("cannot apply (%s) to %q: target contains no letters", mode, word)
	}

	switch mode {
	case "up":
		return strings.ToUpper(word), nil
	case "low":
		return strings.ToLower(word), nil
	default: // "cap"
		r := []rune(word)
		for i, char := range r {
			if unicode.IsLetter(char) {
				r[i] = unicode.ToUpper(char)
				break
			}
		}
		return string(r), nil
	}
}
