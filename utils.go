package main

import (
	"strconv"
	"strings"
	"unicode"
)

func ProcessText(text string) string {

	words := strings.Fields(text)

	words = HandleHex(words)
	words = HandleBin(words)
	words = HandleCase(words)
	words = FixArticles(words)

	result := strings.Join(words, " ")

	result = FixPunctuation(result)
	result = FixQuotes(result)

	return result
}

func HandleHex(words []string) []string {

	for i := 1; i < len(words); i++ {

		if words[i] == "(hex)" {

			val, err := strconv.ParseInt(words[i-1], 16, 64)

			if err == nil {
				words[i-1] = strconv.Itoa(int(val))
			}

			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return words
}

func HandleBin(words []string) []string {

	for i := 1; i < len(words); i++ {

		if words[i] == "(bin)" {

			val, err := strconv.ParseInt(words[i-1], 2, 64)

			if err == nil {
				words[i-1] = strconv.Itoa(int(val))
			}

			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return words
}

func HandleCase(words []string) []string {

	for i := 0; i < len(words); i++ {

		switch words[i] {

		case "(up)":
			if i > 0 {
				words[i-1] = strings.ToUpper(words[i-1])
			}
			words = append(words[:i], words[i+1:]...)
			i--

		case "(low)":
			if i > 0 {
				words[i-1] = strings.ToLower(words[i-1])
			}
			words = append(words[:i], words[i+1:]...)
			i--

		case "(cap)":
			if i > 0 {
				words[i-1] = Capitalize(words[i-1])
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return words
}

func Capitalize(word string) string {

	if len(word) == 0 {
		return word
	}

	first := strings.ToUpper(string(word[0]))
	rest := strings.ToLower(word[1:])

	return first + rest
}

func FixArticles(words []string) []string {

	vowels := "aeiouhAEIOUH"

	for i := 0; i < len(words)-1; i++ {

		if strings.ToLower(words[i]) == "a" {

			first := rune(words[i+1][0])

			if strings.ContainsRune(vowels, first) {

				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}

	return words
}

func FixPunctuation(text string) string {

	punct := []string{".", ",", "!", "?", ":", ";"}

	for _, p := range punct {

		text = strings.ReplaceAll(text, " "+p, p)
		text = strings.ReplaceAll(text, p+"  ", p+" ")
	}

	text = strings.ReplaceAll(text, " ,", ",")
	text = strings.ReplaceAll(text, " .", ".")
	text = strings.ReplaceAll(text, " !", "!")
	text = strings.ReplaceAll(text, " ?", "?")

	return text
}

func FixQuotes(text string) string {

	text = strings.ReplaceAll(text, "' ", "'")
	text = strings.ReplaceAll(text, " '", "'")

	return text
}

func IsVowel(r rune) bool {

	r = unicode.ToLower(r)

	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' || r == 'h'
}
