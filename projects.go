package main

import (
	"fmt"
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

		}
	}
	return strings.Join(w, " ")
}

func Hex(str string) string {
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


func up(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {
		if w[i] == "(up)" && i > 0 {
			s := w[i-1]
			if len(s) > 0 {
				w[i-1] = strings.ToUpper(s[1:])
				w = append(w[:i], w[i+1:]...)
			}
		}
	}
	return strings.Join(w, " ")
}


func low(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {
		if w[i] == "(low)" && i > 0 {
			s := w[i-1]
			if len(s) > 0 {
				w[i-1] = strings.ToLower(s[1:])
				w = append(w[:i], w[i+1:]...)
			}
		}
	}
	return strings.Join(w, " ")
}


func cap(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {
		if w[i] == "(cap)" && i > 0 {
			s := w[i-1]
			if len(s) > 0 {
				w[i-1] = strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
				w = append(w[:i], w[i+1:]...)
			}
		}
	}
	return strings.Join(w, " ")
}

func cap(str string) string {
	w := strings.Fields(str)

	for i := 0; i < len(w); i++ {

		if strings.HasPrefix(w[i], "(") && !strings.HasSuffix(w[i], ")") {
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
		}
	}
	return strings.Join(w, " ")
}



