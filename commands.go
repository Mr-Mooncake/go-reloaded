package main

import (
	"fmt"
	"regexp"
	"strings"
)

var cmdRe = regexp.MustCompile(`\(+\s*([a-zA-Z]+)([^)]*)\)+`)

var digitsOnlyRe = regexp.MustCompile(`^[0-9]+$`)

func normalizeCommands(text string) (string, error) {
	var err error

	result := cmdRe.ReplaceAllStringFunc(text, func(m string) string {
		if err != nil {
			return m
		}

		sub := cmdRe.FindStringSubmatch(m)
		mode := sub[1]
		rest := strings.TrimSpace(sub[2])

		if mode != strings.ToLower(mode) {
			err = fmt.Errorf("invalid command formatting %q: command modes must be lowercase", m)
			return m
		}

		switch mode {
		case "up", "low", "cap":
			if rest == "" {
				return " (" + mode + ") "
			}

			if !strings.HasPrefix(rest, ",") {
				err = fmt.Errorf("invalid command formatting %q", m)
				return m
			}

			args := strings.Split(rest[1:], ",")
			if len(args) > 1 {
				err = fmt.Errorf("invalid command %q: expected at most 1 argument, got %d", m, len(args))
				return m
			}

			numStr := strings.TrimSpace(args[0])
			if numStr == "" {
				err = fmt.Errorf("invalid command %q: missing number after comma", m)
				return m
			}

			if !digitsOnlyRe.MatchString(numStr) {
				err = fmt.Errorf("invalid argument %q in command %q: count must be a positive decimal integer", numStr, m)
				return m
			}

			return " (" + mode + "," + numStr + ") "

		case "hex", "bin":
			if rest != "" {
				err = fmt.Errorf("invalid command %q: (%s) does not take any arguments", m, mode)
				return m
			}
			return " (" + mode + ") "

		default:
			err = fmt.Errorf("unknown command %q", m)
			return m
		}
	})

	if err != nil {
		return "", err
	}

	return result, nil
}
