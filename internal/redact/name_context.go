package redact

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yetone/magpie/internal/lazyre"
)

var declaredName = lazyre.New(`姓名[ \t]*["”]?[ \t]*[是为:：=][ \t]*["'“]?([\p{Han}]{2,4})(?:$|[^\p{Han}])`)

func declaredChineseNameSpans(text string) []span {
	if !strings.Contains(text, "姓名") {
		return nil
	}
	var found []span
	for _, match := range declaredName.FindAllStringSubmatchIndex(text, -1) {
		start, end := match[2], match[3]
		value := text[start:end]
		characters := []rune(value)
		surnameLength := 0
		for _, surname := range zhCompound {
			if strings.HasPrefix(value, surname) {
				surnameLength = 2
				break
			}
		}
		if surnameLength == 0 && isSurname[characters[0]] {
			surnameLength = 1
		}
		if surnameLength > 0 && len(characters) > surnameLength && len(characters) <= surnameLength+2 && !zhWordShaped(value) {
			found = append(found, span{start, end, "PERSON", ByRule, 0, false})
		}
	}
	return found
}

func declaredChineseNames(texts []string) map[string]bool {
	var names map[string]bool
	for _, text := range texts {
		for _, found := range declaredChineseNameSpans(text) {
			if names == nil {
				names = make(map[string]bool)
			}
			names[text[found.start:found.end]] = true
		}
	}
	return names
}

func requestChineseNameSpans(text string, names map[string]bool) []span {
	if len(names) == 0 {
		return nil
	}
	var found []span
	for start := 0; start < len(text); {
		character, width := utf8.DecodeRuneInString(text[start:])
		if unicode.Is(unicode.Han, character) {
			end, matchedEnd := start, start
			for length := 1; length <= 4 && end < len(text); length++ {
				next, nextWidth := utf8.DecodeRuneInString(text[end:])
				if !unicode.Is(unicode.Han, next) {
					break
				}
				end += nextWidth
				if length >= 2 && names[text[start:end]] && requestNameAlone(text, start, end) && !packageAt(text, start, end) {
					matchedEnd = end
				}
			}
			if matchedEnd > start {
				found = append(found, span{start, matchedEnd, "PERSON", ByRule, 0, false})
				width = matchedEnd - start
			}
		}
		start += width
	}
	return found
}

func requestNameAlone(text string, start, end int) bool {
	if start > 0 {
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		if unicode.IsLetter(before) || unicode.IsDigit(before) || before == '_' {
			return false
		}
	}
	if end < len(text) {
		after, _ := utf8.DecodeRuneInString(text[end:])
		if unicode.IsLetter(after) || unicode.IsDigit(after) || after == '_' {
			return false
		}
	}
	return true
}
