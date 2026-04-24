package transform

import (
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

		}
	}
	return strings.Join(w, " ")
}


func transformText(text string) string {
	text = Hex(text)
	text = Bin(text)
	return text
}

