package app

import "unicode/utf16"

func replaceRange(text string, start, end int, with string) string {
	units := utf16.Encode([]rune(text))
	end = max(0, min(end, len(units)))
	start = max(0, min(start, end))
	return string(utf16.Decode(units[:start])) + with + string(utf16.Decode(units[end:]))
}
