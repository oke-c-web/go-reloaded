package main

import (
	"strings"
)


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
