package main

import "testing"

func run(t *testing.T, in, want string) {
	t.Helper()
	got, err := Process(in)
	if err != nil {
		t.Fatalf("Process(%q) returned error: %v", in, err)
	}
	if got != want {
		t.Errorf("Process(%q) = %q, want %q", in, got, want)
	}
}

func TestHexConversion(t *testing.T) {
	run(t, "1E (hex) files were added", "30 files were added")
}

func TestBinConversion(t *testing.T) {
	run(t, "It has been 10 (bin) years", "It has been 2 years")
}

func TestUpperCase(t *testing.T) {
	run(t, "Ready, set, go (up) !", "Ready, set, GO!")
}

func TestLowerCase(t *testing.T) {
	run(t, "I should stop SHOUTING (low)", "I should stop shouting")
}

func TestCapitalize(t *testing.T) {
	run(t, "Welcome to the Brooklyn bridge (cap)", "Welcome to the Brooklyn Bridge")
}

func TestCaseWithCount(t *testing.T) {
	run(t, "This is so exciting (up, 2)", "This is SO EXCITING")
}

func TestPunctuationSpacing(t *testing.T) {
	run(t, "I was sitting over there ,and then BAMM !!", "I was sitting over there, and then BAMM!!")
}

func TestPunctuationGroups(t *testing.T) {
	run(t, "I was thinking ... You were right", "I was thinking... You were right")
}

func TestApostropheSingleWord(t *testing.T) {
	run(t, "I am exactly how they describe me: ' awesome '", "I am exactly how they describe me: 'awesome'")
}

func TestApostropheMultiWord(t *testing.T) {
	run(t, "As Elton John said: ' I am the best '", "As Elton John said: 'I am the best'")
}

func TestApostropheKeepsContractions(t *testing.T) {
	run(t, "I can't believe it's true", "I can't believe it's true")
}

func TestArticleAn(t *testing.T) {
	run(t, "There it was. A amazing rock!", "There it was. An amazing rock!")
}

func TestArticleUnchangedBeforeConsonant(t *testing.T) {
	run(t, "I need a pen", "I need a pen")
}

func TestFullExample(t *testing.T) {
	run(t,
		"Simply add 42 (hex) and 10 (bin) and you will see the result is 68.",
		"Simply add 66 and 2 and you will see the result is 68.")
}

func TestHexMissingNumberErrors(t *testing.T) {
	if _, err := Process("(hex) is broken"); err == nil {
		t.Error("expected error for (hex) with no preceding number")
	}
}

func TestCaseCommandMissingWordsErrors(t *testing.T) {
	if _, err := Process("go (up, 3)"); err == nil {
		t.Error("expected error for (up,3) without enough preceding words")
	}
}

func TestInvalidHexNumberErrors(t *testing.T) {
	if _, err := convertNumbers([]string{"zz", "(hex)"}); err == nil {
		t.Error("expected error for invalid hex number")
	}
}

func TestExtraBrackets(t *testing.T) {
	run(t, "this is very exciting (((((up, 3)))))", "this IS VERY EXCITING")
}

func TestCommaWithNoNumberErrors(t *testing.T) {
	if _, err := Process("this is very exciting (up,)"); err == nil {
		t.Error("expected error for (up,) with no number")
	}
}

func TestHexWithNumberErrors(t *testing.T) {
	if _, err := Process("2A (hex,3) done"); err == nil {
		t.Error("expected error for (hex,3) - hex takes no number")
	}
}

func TestStandaloneApostropheRemoved(t *testing.T) {
	run(t, "hello my ' name is this", "hello my name is this")
}
