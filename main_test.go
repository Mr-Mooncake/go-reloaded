package main

import "testing"

// =========================
// HEX
// =========================

func TestConvertHex(t *testing.T) {
	input := "Simply add 42 (hex) and 1E (hex)."
	expected := "Simply add 66 and 30 ."

	result, err := convertHex(input)

	if err != nil {
		t.Fatal(err)
	}

	if result != expected {
		t.Errorf("convertHex() = %q, expected %q", result, expected)
	}
}

func TestConvertHexLowercase(t *testing.T) {
	input := "42 (hex)"
	expected := "66"

	result, err := convertHex(input)

	if err != nil {
		t.Fatal(err)
	}

	if result != expected {
		t.Errorf("convertHex() = %q, expected %q", result, expected)
	}
}

func TestConvertHexInvalid(t *testing.T) {
	input := "GG (hex)"

	_, err := convertHex(input)

	if err == nil {
		t.Error("expected an error for invalid hexadecimal number")
	}
}

// =========================
// BINARY
// =========================

func TestConvertBin(t *testing.T) {
	input := "Simply add 10 (bin)."
	expected := "Simply add 2 ."

	result, err := convertBin(input)

	if err != nil {
		t.Fatal(err)
	}

	if result != expected {
		t.Errorf("convertBin() = %q, expected %q", result, expected)
	}
}

func TestConvertBinInvalid(t *testing.T) {
	input := "102 (bin)"

	_, err := convertBin(input)

	if err == nil {
		t.Error("expected an error for invalid binary number")
	}
}

// =========================
// CASE - BASIC
// =========================

func TestConvertUp(t *testing.T) {
	input := "Ready, set, go (up)"
	expected := "Ready, set, GO"

	result, err := convertCase(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertLow(t *testing.T) {
	input := "I should stop SHOUTING (low)"
	expected := "I should stop shouting"

	result, err := convertCase(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertCap(t *testing.T) {
	input := "Welcome to the Brooklyn bridge (cap)"
	expected := "Welcome to the Brooklyn Bridge"

	result, err := convertCase(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

// =========================
// CASE - NUMBERS
// =========================

func TestConvertUpNumber(t *testing.T) {
	input := "This is so exciting (up, 2)"
	expected := "This is SO EXCITING"

	result, err := convertCase(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertLowNumber(t *testing.T) {
	input := "I REALLY LIKE THIS VERY MUCH (low, 3)"
	expected := "I REALLY LIKE this very much"

	result, err := convertCase(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestConvertCapNumber(t *testing.T) {
	input := "it was the age of foolishness (cap, 6)"
	expected := "It Was The Age Of Foolishness"

	result, err := convertCase(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

// =========================
// CASE - ERRORS
// =========================

func TestIncompleteLowCommand(t *testing.T) {
	input := "hello (low,"

	_, err := sanitizeText(input)

	if err == nil {
		t.Error("expected error for incomplete (low, command")
	}
}

func TestIncompleteLowCommandNoComma(t *testing.T) {
	input := "hello (low"

	_, err := sanitizeText(input)

	if err == nil {
		t.Error("expected error for incomplete (low command")
	}
}

func TestInvalidCapNumber(t *testing.T) {
	input := "hello (cap, abc)"

	_, err := sanitizeText(input)

	if err == nil {
		t.Error("expected error for invalid cap number")
	}
}

func TestCapAtBeginning(t *testing.T) {
	input := "(cap)"

	_, err := convertCase(input)

	if err == nil {
		t.Error("expected error when (cap) has no previous word")
	}
}

func TestLowAtBeginning(t *testing.T) {
	input := "(low)"

	_, err := convertCase(input)

	if err == nil {
		t.Error("expected error when (low) has no previous word")
	}
}

func TestUpAtBeginning(t *testing.T) {
	input := "(up)"

	_, err := convertCase(input)

	if err == nil {
		t.Error("expected error when (up) has no previous word")
	}
}

func TestLowZero(t *testing.T) {
	input := "(low, 0)"

	_, err := convertCase(input)

	if err == nil {
		t.Error("expected error for (low, 0)")
	}
}

func TestUpZero(t *testing.T) {
	input := "(up, 0)"

	_, err := convertCase(input)

	if err == nil {
		t.Error("expected error for (up, 0)")
	}
}

func TestCapZero(t *testing.T) {
	input := "(cap, 0)"

	_, err := convertCase(input)

	if err == nil {
		t.Error("expected error for (cap, 0)")
	}
}

func TestUpNotEnoughWords(t *testing.T) {
	input := "hello (up, 2)"

	_, err := convertCase(input)

	if err == nil {
		t.Error("expected error when there are not enough words")
	}
}

// =========================
// CASE - PUNCTUATION
// =========================

func TestCaseWithPunctuation(t *testing.T) {
	input := "Hello, (low)"
	expected := "hello,"

	result, err := convertCase(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestCaseWithPunctuationAndNumber(t *testing.T) {
	input := "hello, world (cap, 2)"
	expected := "Hello, World"

	result, err := convertCase(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

// =========================
// SANITIZATION
// =========================

func TestSanitizeExtraParentheses(t *testing.T) {
	input := "Hello (((((up))))) world."
	expected := "Hello (up) world."

	result, err := sanitizeText(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

func TestSanitizeHelloParentheses(t *testing.T) {
	input := "(Hello)))), (low)"
	expected := "(Hello), (low)"

	result, err := sanitizeText(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != expected {
		t.Errorf("sanitizeText() = %q, expected %q", result, expected)
	}
}

// =========================
// APOSTROPHES
// =========================

func TestApostrophes(t *testing.T) {
	input := "I am exactly how they describe me: ' awesome '"
	expected := "I am exactly how they describe me: awesome"

	result := fixApostrophes(input)

	if result != expected {
		t.Errorf("fixApostrophes() = %q, expected %q", result, expected)
	}
}

func TestContractionApostrophes(t *testing.T) {
	input := "can't shouldn't won't"
	expected := "can't shouldn't won't"

	result := fixApostrophes(input)

	if result != expected {
		t.Errorf("fixApostrophes() = %q, expected %q", result, expected)
	}
}

func TestStandaloneApostrophe(t *testing.T) {
	input := "hello ' world"
	expected := "hello world"

	result := fixApostrophes(input)

	if result != expected {
		t.Errorf("fixApostrophes() = %q, expected %q", result, expected)
	}
}

func TestStandaloneApostropheAfterWord(t *testing.T) {
	input := "can't up '"
	expected := "can't up"

	result := fixApostrophes(input)

	if result != expected {
		t.Errorf("fixApostrophes() = %q, expected %q", result, expected)
	}
}

func TestMultipleStandaloneApostrophes(t *testing.T) {
	input := "hello ' world ' again"
	expected := "hello world again"

	result := fixApostrophes(input)

	if result != expected {
		t.Errorf("fixApostrophes() = %q, expected %q", result, expected)
	}
}

// =========================
// PUNCTUATION
// =========================

func TestPunctuation(t *testing.T) {
	input := "Punctuation tests are ... kinda boring ,what do you think ?"
	expected := "Punctuation tests are... kinda boring, what do you think?"

	result := fixPunctuation(input)

	if result != expected {
		t.Errorf("fixPunctuation() = %q, expected %q", result, expected)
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

func TestEllipsis(t *testing.T) {
	input := "I love you ..."
	expected := "I love you..."

	result := fixPunctuation(input)

	if result != expected {
		t.Errorf("fixPunctuation() = %q, expected %q", result, expected)
	}
}

// =========================
// ARTICLES
// =========================

func TestArticles(t *testing.T) {
	input := "There it was. A amazing rock!"
	expected := "There it was. An amazing rock!"

	result := fixArticles(input)

	if result != expected {
		t.Errorf("fixArticles() = %q, expected %q", result, expected)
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

// =========================
// FULL PIPELINE
// =========================

func TestFullPipeline(t *testing.T) {
	input := "(Hello)))), (low) my name is hUSSAIN (cap) i love you (cap, 3)... 1E (hex)"

	expected := "(hello), my name is Hussain I Love You... 30"

	text, err := sanitizeText(input)
	if err != nil {
		t.Fatalf("sanitizeText() error: %v", err)
	}

	text, err = convertHex(text)
	if err != nil {
		t.Fatalf("convertHex() error: %v", err)
	}

	text, err = convertBin(text)
	if err != nil {
		t.Fatalf("convertBin() error: %v", err)
	}

	text, err = convertCase(text)
	if err != nil {
		t.Fatalf("convertCase() error: %v", err)
	}

	text = fixPunctuation(text)
	text = fixApostrophes(text)
	text = fixArticles(text)

	if text != expected {
		t.Errorf("full pipeline = %q, expected %q", text, expected)
	}
}

func TestCapWithEllipsis(t *testing.T) {
	input := "i love you (cap, 2) ..."

	result, err := convertCase(input)
	if err != nil {
		t.Fatalf("convertCase() returned error: %v", err)
	}

	expected := "i Love You..."

	if result != expected {
		t.Errorf("convertCase() = %q, expected %q", result, expected)
	}
}

func TestInvalidHexNumber(t *testing.T) {
	input := "Hello (hex)"

	_, err := convertHex(input)

	if err == nil {
		t.Error("expected an error for invalid hex number")
	}
}

func TestInvalidHexWithNumber(t *testing.T) {
	input := "Hello 1E (hex, 2)"

	_, err := convertHex(input)

	if err == nil {
		t.Error("expected an error for invalid hex command")
	}
}

func TestInvalidBinNumber(t *testing.T) {
	input := "Hello (bin)"

	_, err := convertBin(input)

	if err == nil {
		t.Error("expected an error for invalid bin number")
	}
}

func TestInvalidBinWithNumber(t *testing.T) {
	input := "Hello 1010 (bin, 2)"

	_, err := convertBin(input)

	if err == nil {
		t.Error("expected an error for invalid bin command")
	}
}

func TestCaseCommandWithNumber(t *testing.T) {
	input := "Hello, 1E (cap)"

	_, err := sanitizeText(input)

	if err == nil {
		t.Error("expected error when applying case command to word starting with a number")
	}
}

func TestCaseCommandNumberMultipleWords(t *testing.T) {
	input := "Hello, 1e test (low, 2)"

	_, err := sanitizeText(input)

	if err == nil {
		t.Error("expected error when applying case command to a word starting with a number")
	}
}

func TestApostrophesMultipleWords(t *testing.T) {
	input := "i said: ' hello world ' ."

	expected := "i said: 'hello world' ."

	result := fixApostrophes(input)

	if result != expected {
		t.Errorf("got %q, expected %q", result, expected)
	}
}

func TestApostropheThenPunctuation(t *testing.T) {
	input := "i said: ' hello world ' ."

	text := fixApostrophes(input)
	text = fixPunctuation(text)

	expected := "i said: 'hello world'."

	if text != expected {
		t.Errorf("got %q, expected %q", text, expected)
	}
}
