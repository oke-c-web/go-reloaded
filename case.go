package main

import (
	"strconv"
	"strings"
)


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
