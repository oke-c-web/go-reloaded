package transform

import (
	
	"regexp"
	"strings"
)

func Punctuation(punc string) string {
	str := regexp.MustCompile(`\s*([.,;?!]+)`)
	punc = str.ReplaceAllLiteralString(punc, "$1")

	st := regexp.MustCompile(`([.,;?!]+)\s*`)
	punc = st.ReplaceAllLiteralString(punc, "$1 $2")

	return punc
}



func Quotes(ote string) string {
	str := regexp.MustCompile(`'\s*(.*?)\s*'`)
	ote = str.ReplaceAllLiteralString(ote, "'$1'")

	st := regexp.MustCompile(`"\s*(.*?)\s*"`)
	ote = st.ReplaceAllLiteralString(ote, `"$1"`)

	return ote
}


func ArticleReverse(st string) string {
	word := strings.Fields(st)

	for i := 0; i < len(word); i++ {
		if word[i] == "a" || word[i] == "an" || word[i] == "A" || word[i] == "An" {
			if i+1 < len(word) {
				next := word[i+1]
				if strings.ContainsAny(string(next[0]), "aeiouhAEIOUH") {
					if word[i] == "A" {
						word[i] = "An"

					} else {
						word[i] = "an"
					}

				} else {
					if word[i] == "An" {
						word[i] = "A"
					} else {
						word[i] = "a"
					}

				}

			}

		}
	}
	return strings.Join(word, " ")

}


func transformText(text string) string {
	text = Quotes(text)
	text = Punctuation(text)
	text = ArticleReverse(text)
	return text
}