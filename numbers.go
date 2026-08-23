package main

import (
	"fmt"
	"regexp"
	"strconv"
)

var (
	hexCmdRe = regexp.MustCompile(`^\(hex\)$`)
	binCmdRe = regexp.MustCompile(`^\(bin\)$`)
)

func convertNumbers(words []string) ([]string, error) {
	out := make([]string, 0, len(words))

	for _, w := range words {
		var base int
		switch {
		case hexCmdRe.MatchString(w):
			base = 16
		case binCmdRe.MatchString(w):
			base = 2
		default:
			out = append(out, w)
			continue
		}

		if len(out) == 0 {
			return nil, fmt.Errorf("%s has no number before it", w)
		}

		last := out[len(out)-1]
		value, err := strconv.ParseInt(last, base, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a valid number for %s", last, w)
		}

		out[len(out)-1] = strconv.FormatInt(value, 10)
	}

	return out, nil
}
