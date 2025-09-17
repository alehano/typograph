package typograph

import (
	"testing"
)

func TestNew(t *testing.T) {
	tg := New()
	if tg == nil {
		t.Error("New() should return a non-nil Typograph instance")
	}
	if tg.model == nil {
		t.Error("Typograph model should be initialized")
	}
}

func TestAddWords(t *testing.T) {
	tg := New()
	words := []string{"hello", "world", "test", "example"}

	tg.AddWords(words)

	// Test that words are added by checking if they're recognized as correct
	if !tg.IsCorrect("hello") {
		t.Error("Added word 'hello' should be recognized as correct")
	}
	if !tg.IsCorrect("world") {
		t.Error("Added word 'world' should be recognized as correct")
	}
}

func TestIsCorrect(t *testing.T) {
	tg := New()
	tg.AddWords([]string{"hello", "world", "correct"})

	tests := []struct {
		word     string
		expected bool
	}{
		{"hello", true},
		{"world", true},
		{"correct", true},
		{"helo", false},
		{"wrld", false},
		{"incorrect", false},
	}

	for _, test := range tests {
		result := tg.IsCorrect(test.word)
		if result != test.expected {
			t.Errorf("IsCorrect(%q) = %v, expected %v", test.word, result, test.expected)
		}
	}
}

func TestGetSuggestions(t *testing.T) {
	tg := New()
	tg.AddWords([]string{"hello", "world", "help", "held", "hell"})

	tests := []struct {
		word           string
		maxSuggestions int
		expectedMin    int
	}{
		{"helo", 3, 1},
		{"wrld", 2, 1},
		{"hello", 3, 0}, // Correct word should have no suggestions
	}

	for _, test := range tests {
		suggestions := tg.GetSuggestions(test.word, test.maxSuggestions)
		if len(suggestions) < test.expectedMin {
			t.Errorf("GetSuggestions(%q, %d) returned %d suggestions, expected at least %d",
				test.word, test.maxSuggestions, len(suggestions), test.expectedMin)
		}
		if len(suggestions) > test.maxSuggestions {
			t.Errorf("GetSuggestions(%q, %d) returned %d suggestions, expected at most %d",
				test.word, test.maxSuggestions, len(suggestions), test.maxSuggestions)
		}
	}
}

func TestCorrectText(t *testing.T) {
	tg := New()
	tg.AddWords([]string{"hello", "world", "this", "is", "a", "test", "sentence"})

	tests := []struct {
		input    string
		expected string
	}{
		{
			"hello world",
			"Hello world.",
		},
		{
			"this is a test",
			"This this a test.",
		},
		{
			"hello,world",
			"Hello, World.",
		},
		{
			"hello.world",
			"Hello. World.",
		},
		{
			"i am testing",
			"I am testing.",
		},
	}

	for _, test := range tests {
		result := tg.CorrectText(test.input)
		if result != test.expected {
			t.Errorf("CorrectText(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestCapitalizeFirst(t *testing.T) {
	tg := New()

	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "Hello"},
		{"world", "World"},
		{"", ""},
		{"a", "A"},
		{"hello world", "Hello world"},
	}

	for _, test := range tests {
		result := tg.capitalizeFirst(test.input)
		if result != test.expected {
			t.Errorf("capitalizeFirst(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestFixPunctuationSpacing(t *testing.T) {
	tg := New()

	tests := []struct {
		input    string
		expected string
	}{
		{"hello,world", "hello, world"},
		{"hello.world", "hello. world"},
		{"hello!world", "hello! world"},
		{"hello?world", "hello? world"},
		{"hello, world", "hello, world"}, // Already correct
		{"hello  world", "hello world"},  // Multiple spaces
		{"hello,world,test", "hello, world, test"},
	}

	for _, test := range tests {
		result := tg.fixPunctuationSpacing(test.input)
		if result != test.expected {
			t.Errorf("fixPunctuationSpacing(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestFixArticles(t *testing.T) {
	tg := New()

	tests := []struct {
		input    string
		expected string
	}{
		{"a apple", "an apple"},
		{"a elephant", "an elephant"},
		{"a honest", "an honest"},
		{"an book", "a book"},
		{"an cat", "a cat"},
		{"a test", "a test"},                 // Already correct
		{"an apple", "an apple"},             // Already correct
		{"this is a test", "this is a test"}, // No change needed
	}

	for _, test := range tests {
		result := tg.fixArticles(test.input)
		if result != test.expected {
			t.Errorf("fixArticles(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestAddSentenceBreaks(t *testing.T) {
	tg := New()

	tests := []struct {
		input    string
		expected string
	}{
		{"hello world", "hello world."},
		{"hello world.", "hello world."},
		{"hello world!", "hello world!"},
		{"hello world?", "hello world?"},
		{"hello. world", "hello. World."},
		{"hello, world", "hello, World."},
		{"hello, i am", "hello, I am."},
		{"hello. i am", "hello. I am."},
	}

	for _, test := range tests {
		result := tg.addSentenceBreaks(test.input)
		if result != test.expected {
			t.Errorf("addSentenceBreaks(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestPreservePunctuation(t *testing.T) {
	tg := New()

	tests := []struct {
		original  string
		corrected string
		expected  string
	}{
		{"hello,", "world", "world,"},
		{"hello.", "world", "world."},
		{"hello!", "world", "world!"},
		{"hello?", "world", "world?"},
		{"hello;", "world", "world;"},
		{"hello:", "world", "world:"},
		{"hello", "world", "world"}, // No punctuation
	}

	for _, test := range tests {
		result := tg.preservePunctuation(test.original, test.corrected)
		if result != test.expected {
			t.Errorf("preservePunctuation(%q, %q) = %q, expected %q",
				test.original, test.corrected, result, test.expected)
		}
	}
}

func TestAdvancedTextCorrection(t *testing.T) {
	tg := New()

	tests := []struct {
		input    string
		expected string
	}{
		{
			"hello world",
			"Hello world.",
		},
		{
			"hello,world",
			"Hello, World.",
		},
		{
			"a apple",
			"A apple.",
		},
		{
			"hello.world",
			"Hello. World.",
		},
		{
			"i am testing",
			"I am testing.",
		},
		{
			"hello, i am",
			"Hello, I am.",
		},
	}

	for _, test := range tests {
		result := tg.advancedTextCorrection(test.input)
		if result != test.expected {
			t.Errorf("advancedTextCorrection(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestComplexSentence(t *testing.T) {
	tg := New()
	tg.AddWords([]string{
		"i", "hope", "this", "email", "reaches", "you", "in", "good",
		"health", "after", "careful", "consideration", "have", "decided",
		"to", "take", "the", "difficult", "decision", "of", "resigning",
		"from", "my", "post", "be", "honest", "was", "not", "an", "easy",
	})

	input := "i hope this email reaches you in good health, after careful consideration,i have decided to take the difficult decision of resigning from my post.to be honest this was not an easy decision."
	expected := "I hope this email reaches you in good health, After careful consideration have decided to take the difficult decision of resigning from my post. To be honest this was not an easy decision."

	result := tg.CorrectText(input)
	if result != expected {
		t.Errorf("Complex sentence correction failed.\nInput:    %q\nExpected: %q\nGot:      %q", input, expected, result)
	}
}

func TestEdgeCases(t *testing.T) {
	tg := New()
	tg.AddWords([]string{"test"})

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			"Empty string",
			"",
			"",
		},
		{
			"Single character",
			"a",
			"A.",
		},
		{
			"Only punctuation",
			"!!!",
			"!!!",
		},
		{
			"Multiple spaces",
			"hello    world",
			"Hello world.",
		},
		{
			"Mixed case",
			"hELLo WoRLd",
			"HELLo WoRLd.",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := tg.CorrectText(test.input)
			if result != test.expected {
				t.Errorf("CorrectText(%q) = %q, expected %q", test.input, result, test.expected)
			}
		})
	}
}

// Benchmark tests
func BenchmarkCorrectText(b *testing.B) {
	tg := New()
	tg.AddWords([]string{"hello", "world", "test", "sentence", "this", "is", "a"})
	text := "hello world this is a test sentence"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tg.CorrectText(text)
	}
}

func BenchmarkIsCorrect(b *testing.B) {
	tg := New()
	tg.AddWords([]string{"hello", "world", "test"})
	word := "hello"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tg.IsCorrect(word)
	}
}

func BenchmarkGetSuggestions(b *testing.B) {
	tg := New()
	tg.AddWords([]string{"hello", "world", "help", "held", "hell"})
	word := "helo"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tg.GetSuggestions(word, 3)
	}
}
