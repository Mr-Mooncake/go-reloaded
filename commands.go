package main

import (
	"fmt"
	"regexp"
	"strings"
)

var cmdRe = regexp.MustCompile(`\(+\s*([a-zA-Z]+)\s*(?:,\s*(-?\d*)\s*)?\)+`)

func normalizeCommands(text string) (string, error) {
	var err error

	result := cmdRe.ReplaceAllStringFunc(text, func(m string) string {
		if err != nil {
			return m
		}

		sub := cmdRe.FindStringSubmatch(m)
		mode, numStr, hasComma := sub[1], sub[2], strings.Contains(m, ",")

		if mode != strings.ToLower(mode) {
			err = fmt.Errorf("invalid command formatting %q: command modes must be lowercase", m)
			return m
		}

		var canonical string
		switch mode {
		case "up", "low", "cap":
			if !hasComma {
				canonical = "(" + mode + ")"
			} else if numStr == "" {
				err = fmt.Errorf("invalid command %q: missing number after comma", m)
				return m
			} else {
				canonical = "(" + mode + "," + numStr + ")"
			}

		case "hex", "bin":
			if hasComma {
				err = fmt.Errorf("invalid command %q: (%s) does not take a number", m, mode)
				return m
			}
			canonical = "(" + mode + ")"

		default:
			err = fmt.Errorf("unknown command %q", m)
			return m
		}

		return " " + canonical + " "
	})

	if err != nil {
		return "", err
	}

	return result, nil
}
