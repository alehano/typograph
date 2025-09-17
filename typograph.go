package typograph

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/sajari/fuzzy"
)

// Typograph represents a text correction engine
type Typograph struct {
	model *fuzzy.Model
}

// New creates a new Typograph instance
func New() *Typograph {
	model := fuzzy.NewModel()
	model.SetThreshold(1)
	model.SetDepth(2)

	return &Typograph{
		model: model,
	}
}

// AddWords adds words to the spellchecker dictionary
func (t *Typograph) AddWords(words []string) {
	t.model.Train(words)
}

// CorrectText performs comprehensive text correction including spelling and punctuation
func (t *Typograph) CorrectText(text string) string {
	// First, do spell checking
	correctedText := t.correctSpelling(text)

	// Then apply advanced text corrections
	return t.advancedTextCorrection(correctedText)
}

// correctSpelling performs spell checking on the text
func (t *Typograph) correctSpelling(text string) string {
	words := strings.Fields(text)
	var correctedWords []string

	for _, word := range words {
		// Remove punctuation for checking
		cleanWord := strings.Trim(word, ".,!?;:")

		// Check if word needs correction
		suggestions := t.model.Suggestions(cleanWord, false)
		if len(suggestions) > 0 && suggestions[0] != cleanWord {
			// Word has suggestions, use the first one
			fixed := suggestions[0]

			// Preserve original punctuation
			fixed = t.preservePunctuation(word, fixed)
			correctedWords = append(correctedWords, fixed)
		} else {
			// Word is correct or no suggestions
			correctedWords = append(correctedWords, word)
		}
	}

	return strings.Join(correctedWords, " ")
}

// advancedTextCorrection applies punctuation and grammar corrections
func (t *Typograph) advancedTextCorrection(text string) string {
	// Capitalize first letter
	text = t.capitalizeFirst(text)

	// Fix standalone lowercase 'i' to 'I'
	text = t.fixStandaloneI(text)

	// Fix spacing around punctuation
	text = t.fixPunctuationSpacing(text)

	// Fix article usage (a/an)
	text = t.fixArticles(text)

	// Add proper sentence breaks
	text = t.addSentenceBreaks(text)

	return text
}

// preservePunctuation preserves punctuation from original word
func (t *Typograph) preservePunctuation(original, corrected string) string {
	punctuation := ""
	if strings.HasSuffix(original, ".") {
		punctuation = "."
	} else if strings.HasSuffix(original, ",") {
		punctuation = ","
	} else if strings.HasSuffix(original, "!") {
		punctuation = "!"
	} else if strings.HasSuffix(original, "?") {
		punctuation = "?"
	} else if strings.HasSuffix(original, ";") {
		punctuation = ";"
	} else if strings.HasSuffix(original, ":") {
		punctuation = ":"
	}

	return corrected + punctuation
}

// capitalizeFirst capitalizes the first letter of the text
func (t *Typograph) capitalizeFirst(text string) string {
	if len(text) == 0 {
		return text
	}
	runes := []rune(text)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// fixStandaloneI capitalizes standalone lowercase 'i' to 'I'
func (t *Typograph) fixStandaloneI(text string) string {
	// Use word boundaries to match standalone 'i' (not part of other words)
	// This regex matches 'i' that is either at the beginning of a word or surrounded by word boundaries
	re := regexp.MustCompile(`\bi\b`)
	return re.ReplaceAllStringFunc(text, func(match string) string {
		return "I"
	})
}

// fixPunctuationSpacing fixes spacing around punctuation marks
func (t *Typograph) fixPunctuationSpacing(text string) string {
	// Add space after comma if missing
	text = regexp.MustCompile(`,([^\s])`).ReplaceAllString(text, `, $1`)

	// Add space after period if missing (but not for abbreviations)
	text = regexp.MustCompile(`\.([a-zA-Z])`).ReplaceAllString(text, `. $1`)

	// Add space after exclamation mark if missing
	text = regexp.MustCompile(`!([a-zA-Z])`).ReplaceAllString(text, `! $1`)

	// Add space after question mark if missing
	text = regexp.MustCompile(`\?([a-zA-Z])`).ReplaceAllString(text, `? $1`)

	// Remove multiple spaces
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, ` `)

	return text
}

// fixArticles fixes article usage (a/an)
func (t *Typograph) fixArticles(text string) string {
	// Fix "a" before vowels to "an" (including 'h' words like "honest", "hour")
	text = regexp.MustCompile(`\ba\s+[aeiouAEIOU]`).ReplaceAllStringFunc(text, func(match string) string {
		return strings.Replace(match, "a ", "an ", 1)
	})

	// Fix "a" before 'h' words that start with vowel sounds
	text = regexp.MustCompile(`\ba\s+[hH](onest|our|onor|onorable)`).ReplaceAllStringFunc(text, func(match string) string {
		return strings.Replace(match, "a ", "an ", 1)
	})

	// Fix "an" before consonants to "a" (basic cases, but not 'h' words)
	text = regexp.MustCompile(`\ban\s+[bcdfgjklmnpqrstvwxyzBCDFGJKLMNPQRSTVWXYZ]`).ReplaceAllStringFunc(text, func(match string) string {
		return strings.Replace(match, "an ", "a ", 1)
	})

	return text
}

// addSentenceBreaks adds proper sentence breaks
func (t *Typograph) addSentenceBreaks(text string) string {
	// Don't add periods to empty strings
	if strings.TrimSpace(text) == "" {
		return text
	}

	// Add periods at the end if missing
	if !strings.HasSuffix(text, ".") && !strings.HasSuffix(text, "!") && !strings.HasSuffix(text, "?") {
		text += "."
	}

	// Capitalize after periods
	text = regexp.MustCompile(`\.\s+([a-z])`).ReplaceAllStringFunc(text, func(match string) string {
		runes := []rune(match)
		runes[2] = unicode.ToUpper(runes[2])
		return string(runes)
	})

	return text
}

// GetSuggestions returns spelling suggestions for a word
func (t *Typograph) GetSuggestions(word string, maxSuggestions int) []string {
	return t.model.Suggestions(word, false)[:min(maxSuggestions, len(t.model.Suggestions(word, false)))]
}

// IsCorrect checks if a word is spelled correctly
func (t *Typograph) IsCorrect(word string) bool {
	suggestions := t.model.Suggestions(word, false)
	return len(suggestions) == 0 || suggestions[0] == word
}

// Helper function to get minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
