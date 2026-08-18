package main

import "testing"

func TestConvertHex(t *testing.T) {
	input := "Simply add 42 (hex) and 1E (hex)."

	expected := "Simply add 66 and 30 ."

	result := convertHex(input)

	if result != expected {
		t.Errorf("convertHex() = %q, expected %q", result, expected)
	}
}

func TestConvertBin(t *testing.T) {
	input := "Simply add 10 (bin)."

	expected := "Simply add 2 ."

	result := convertBin(input)

	if result != expected {
		t.Errorf("convertBin() = %q, expected %q", result, expected)
	}
}

func TestConvertUp(t *testing.T) {
	input := "Ready, set, go (up)"

	expected := "Ready, set, GO"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertLow(t *testing.T) {
	input := "I should stop SHOUTING (low)"

	expected := "I should stop shouting"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertCap(t *testing.T) {
	input := "Welcome to the Brooklyn bridge (cap)"

	expected := "Welcome to the Brooklyn Bridge"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertUpNumber(t *testing.T) {
	input := "This is so exciting (up, 2)"

	expected := "This is SO EXCITING"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertLowNumber(t *testing.T) {
	input := "I REALLY LIKE THIS VERY MUCH (low, 3)"

	expected := "I REALLY LIKE this very much"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertCapNumber(t *testing.T) {
	input := "it was the age of foolishness (cap, 6)"

	expected := "It Was The Age Of Foolishness"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestPunctuation(t *testing.T) {
	input := "Punctuation tests are ... kinda boring ,what do you think ?"

	expected := "Punctuation tests are... kinda boring, what do you think?"

	result := fixPunctuation(input)

	if result != expected {
		t.Errorf("fixPunctuation() = %q, expected %q", result, expected)
	}
}

func TestApostrophes(t *testing.T) {
	input := "I am exactly how they describe me: ' awesome '"

	expected := "I am exactly how they describe me: 'awesome'"

	result := fixApostrophes(input)

	if result != expected {
		t.Errorf("fixApostrophes() = %q, expected %q", result, expected)
	}
}

func TestArticles(t *testing.T) {
	input := "There it was. A amazing rock!"

	expected := "There it was. An amazing rock!"

	result := fixArticles(input)

	if result != expected {
		t.Errorf("fixArticles() = %q, expected %q", result, expected)
	}
}

func TestPunctuationGroups(t *testing.T) {
	input := "What ? !"

	expected := "What?!"

	result := fixPunctuation(input)

	if result != expected {
		t.Errorf("fixPunctuation() = %q, expected %q", result, expected)
	}
}

func TestMultiplePunctuation(t *testing.T) {
	input := "BAMM ! !"

	expected := "BAMM!!"

	result := fixPunctuation(input)

	if result != expected {
		t.Errorf("fixPunctuation() = %q, expected %q", result, expected)
	}
}

func TestArticleWithLowercase(t *testing.T) {
	input := "This is a amazing example."

	expected := "This is an amazing example."

	result := fixArticles(input)

	if result != expected {
		t.Errorf("fixArticles() = %q, expected %q", result, expected)
	}
}

func TestArticleWithH(t *testing.T) {
	input := "He is a honest man."

	expected := "He is an honest man."

	result := fixArticles(input)

	if result != expected {
		t.Errorf("fixArticles() = %q, expected %q", result, expected)
	}
}

func TestArticleWithConsonant(t *testing.T) {
	input := "This is a dog."

	expected := "This is a dog."

	result := fixArticles(input)

	if result != expected {
		t.Errorf("fixArticles() = %q, expected %q", result, expected)
	}
}

func TestApostropheAfterWord(t *testing.T) {
	input := "can't up '"

	expected := "can'tup'"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeCaseCommands(t *testing.T) {
	input := "Hello (((((up))))) world."

	expected := "Hello (up) world."

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeAttachedCommand(t *testing.T) {
	input := "ASDASDFsdfg((((((((((((up))))))))))))"

	expected := "ASDASDFsdfg(up)"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeExtraLowParentheses(t *testing.T) {
	input := "HELLO (((low)))"

	expected := "HELLO (low)"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeExtraCapParentheses(t *testing.T) {
	input := "hello (((cap)))"

	expected := "hello (cap)"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestUpAtBeginning(t *testing.T) {
	input := "(up) hello"

	expected := "(up) hello"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestMultipleCaseCommands(t *testing.T) {
	input := "hello (up) WORLD (low) test (cap)"

	expected := "HELLO world Test"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestCaseZero(t *testing.T) {
	input := "hello world (up, 0)"

	expected := "hello world"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestCaseTooManyWords(t *testing.T) {
	input := "hello (up, 10)"

	expected := "HELLO"

	result := convertCase(input)

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestEmptyInput(t *testing.T) {
	input := ""

	expected := ""

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestExtraSpaces(t *testing.T) {
	input := "hello     world"

	expected := "hello world"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeExtraParentheses(t *testing.T) {
	input := "Hello (((((((up))))))) world."

	expected := "Hello (up) world."

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeAllCommands(t *testing.T) {
	input := "hello (((up))) world (((low))) test (((cap)))"

	expected := "hello (up) world (low) test (cap)"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeAttachedUp(t *testing.T) {
	input := "ASDASDFsdfg((((((((up))))))))"

	expected := "ASDASDFsdfg(up)"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeAttachedLow(t *testing.T) {
	input := "hello((((low))))"

	expected := "hello(low)"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeAttachedCap(t *testing.T) {
	input := "hello((((cap))))"

	expected := "hello(cap)"

	result := sanitizeText(input)

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}
