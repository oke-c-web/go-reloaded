package main

import (
	"regexp"
	"strconv"
	"strings"
)

func Hex(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {
		if w[i] == "(hex)" && i > 0 {
			conv, err := strconv.ParseInt(w[i-1], 16, 64)
			if err == nil {
				w[i-1] = strconv.FormatInt(conv, 10)
			}
			w = append(w[:i], w[i+1:]...)
			i--

		}
	}
	return strings.Join(w, " ")
}

func Bin(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {
		if w[i] == "(bin)" && i > 0 {
			conv, err := strconv.ParseInt(w[i-1], 2, 64)
			if err == nil {
				w[i-1] = strconv.FormatInt(conv, 10)
			}
			w = append(w[:i], w[i+1:]...)
			i--

		}
	}
	return strings.Join(w, " ")
}

func Up(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {
		if w[i] == "(up)" && i > 0 {
			s := w[i-1]
			if len(s) > 0 {
				w[i-1] = strings.ToUpper(s)
				w = append(w[:i], w[i+1:]...)
				i--
			}
		}
	}
	return strings.Join(w, " ")
}

func Low(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {
		if w[i] == "(low)" && i > 0 {
			s := w[i-1]
			if len(s) > 0 {
				w[i-1] = strings.ToLower(s)
				w = append(w[:i], w[i+1:]...)
				i--
			}
		}
	}
	return strings.Join(w, " ")
}

func Cap(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {
		if w[i] == "(cap)" && i > 0 {
			s := w[i-1]
			if len(s) > 0 {
				w[i-1] = strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
				w = append(w[:i], w[i+1:]...)
				i--
			}
		}
	}
	return strings.Join(w, " ")
}

func UpperN(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {

		if i+1 < len(w) && strings.HasPrefix(w[i], "(") && !strings.HasSuffix(w[i], ")") {
			a := w[i] + w[i+1]
			a = strings.Trim(a, "()")
			b := strings.Split(a, ",")
			commad := b[0]
			n, _ := strconv.Atoi(b[1])

			for j := 1; j <= n && i-j >= 0; j++ {
				switch commad {
				case "up":
					w[i-j] = strings.ToUpper(w[i-j])
				case "low":
					w[i-j] = strings.ToLower(w[i-j])
				case "cap":
					s := w[i-j]
					if len(s) > 0 {
						w[i-j] = strings.ToUpper(s[:1]) + strings.ToLower(s[1:])

					}
				}

			}
			w = append(w[:i], w[i+2:]...)
			i--
		}
	}
	return strings.Join(w, " ")
}

func Punctuation(punc string) string {
	str := regexp.MustCompile(`\s*([.,;?!]+)`)
	punc = str.ReplaceAllString(punc, "$1")

	st := regexp.MustCompile(`([.,;?!]+)\s*`)
	punc = st.ReplaceAllString(punc, "$1 $2")

	return punc
}

func Quotes(ote string) string {
	str := regexp.MustCompile(`'\s*(.*?)\s*'`)
	ote = str.ReplaceAllString(ote, "'$1'")

	st := regexp.MustCompile(`"\s*(.*?)\s*"`)
	ote = st.ReplaceAllString(ote, `"$1"`)

	return ote
}

func Article(st string) string {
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

// Main processing pipeline
func processText(text string) string {
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = Hex(line)
		line = Bin(line)
		line = Up(line)
		line = Low(line)
		line = Cap(line)
		line = UpperN(line)
		line = Punctuation(line)
		line = Quotes(line)
		line = Article(line)

		lines[i] = line
	}

	return strings.Join(lines, "\n")
}
