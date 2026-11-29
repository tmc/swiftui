//go:build darwin && arm64

package main

import "strings"

const initialText = "# Welcome\n\nThis is a **markdown** editor.\n\n- Item one\n- Item two\n\n# Another Section\n\nEdit on the left to see the live preview on the right."

type lineKind uint8

const (
	paragraph lineKind = iota
	heading
	listItem
	blank
)

type previewLine struct {
	kind lineKind
	text string
}

func previewLines(text string) []previewLine {
	var lines []previewLine
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "# "):
			lines = append(lines, previewLine{heading, strings.TrimPrefix(line, "# ")})
		case strings.HasPrefix(line, "- "):
			lines = append(lines, previewLine{listItem, strings.TrimPrefix(line, "- ")})
		case line == "":
			lines = append(lines, previewLine{kind: blank})
		default:
			lines = append(lines, previewLine{paragraph, line})
		}
	}
	return lines
}
