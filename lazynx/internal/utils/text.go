package utils

import "strings"

func Indent(text string, indent int) string {
	return strings.Repeat(" ", indent) + text
}

func PadEnd(text string, length int) string {
	return text + strings.Repeat(" ", length-len(text))
}
