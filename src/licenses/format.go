// License formatting restores prose paragraphs and wraps them for readable plain
// text while retaining headings, list markers, and indentation.
package licenses

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// LineWidth is the plain-text width used by GitHub's Choose a License catalog.
const LineWidth = 78

var listPrefix = regexp.MustCompile(`^(?:[0-9]+[.)]|\([0-9a-zA-Z]+\)|[a-zA-Z][.)]|[-*+])\s+`)

// expandTabs preserves indentation columns using conventional eight-column tabs.
func expandTabs(line string) string {
	var result strings.Builder
	column := 0
	for _, char := range line {
		if char == '\t' {
			spaces := 8 - column%8
			result.WriteString(strings.Repeat(" ", spaces))
			column += spaces
		} else {
			result.WriteRune(char)
			column++
		}
	}
	return result.String()
}

// heading recognizes common standalone license metadata and short title-case
// headings. Plain text does not encode all paragraph boundaries unambiguously.
func heading(text string, blockStart bool) bool {
	if strings.HasPrefix(text, "Copyright ") || strings.HasPrefix(text, "Copyright (") ||
		strings.HasPrefix(text, "Version ") || strings.HasPrefix(text, "http://") || strings.HasPrefix(text, "https://") {
		return true
	}
	if !blockStart || utf8.RuneCountInString(text) > 65 || listPrefix.MatchString(text) {
		return false
	}
	if strings.ToUpper(text) == text && strings.ToLower(text) != text {
		return true
	}
	if strings.ContainsAny(text, ".,;:\"()") {
		return false
	}
	for _, word := range strings.Fields(text) {
		first, _ := utf8.DecodeRuneInString(word)
		if !unicode.IsUpper(first) && !strings.Contains(" a an and as at by for from in of on or the to with your ", " "+word+" ") {
			return false
		}
	}
	return true
}

// wrapParagraph never splits words or URLs. Continuations of list items align
// with their text rather than with the marker.
func wrapParagraph(text, first, continuation string) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	// An inline marker such as "(i)" or "v." must not become the beginning
	// of a wrapped line, where the next formatting pass would see a new list.
	var tokens []string
	for _, word := range words {
		if len(tokens) > 0 && listPrefix.MatchString(word+" ") {
			tokens[len(tokens)-1] += " " + word
		} else {
			tokens = append(tokens, word)
		}
	}
	var lines []string
	line := first
	width := utf8.RuneCountInString(first)
	hasWord := false
	for _, word := range tokens {
		length := utf8.RuneCountInString(word)
		if hasWord && width+1+length > LineWidth {
			lines = append(lines, line)
			line = continuation
			width = utf8.RuneCountInString(continuation)
			hasWord = false
		}
		if hasWord {
			line += " "
			width++
		}
		line += word
		width += length
		hasWord = true
	}
	return append(lines, line)
}

// Format joins hard-wrapped prose and wraps it at 78 Unicode code points using
// LF line endings and a final newline. Blank lines, recognized headings, list
// items, and changes of indentation delimit paragraphs. Tabs expand to spaces.
// Words and punctuation are unchanged; whitespace is normalized. Indivisible
// words/URLs (or indentation) may exceed the width. Layout recovery is heuristic:
// this function is for license prose, not arbitrary preformatted tables or code.
func Format(text string) string {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	var output []string
	var paragraph, indent, first, continuation string
	list := false
	flush := func() {
		if paragraph != "" {
			output = append(output, wrapParagraph(paragraph, first, continuation)...)
			paragraph = ""
		}
	}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRightFunc(expandTabs(raw), unicode.IsSpace)
		if strings.TrimSpace(line) == "" {
			flush()
			if len(output) > 0 && output[len(output)-1] != "" {
				output = append(output, "")
			}
			continue
		}
		body := strings.TrimLeft(line, " ")
		padding := line[:len(line)-len(body)]
		// SPDX includes ASCII boxes (notably MPL). Their stars and padding are
		// document decoration, not bullets with very deep continuation indents.
		if strings.HasPrefix(body, "*") && strings.HasSuffix(body, "*") {
			flush()
			output = append(output, line)
			continue
		}
		if heading(body, paragraph == "") {
			flush()
			output = append(output, wrapParagraph(body, padding, padding)...)
			continue
		}
		marker := listPrefix.FindString(body)
		if paragraph != "" && (marker != "" || (padding != indent && !(list && padding == continuation))) {
			flush()
		}
		if paragraph == "" {
			indent = padding
			prefix := marker
			if marker != "" {
				prefix = strings.TrimSpace(marker) + " "
			}
			first = padding + prefix
			continuation = padding
			list = marker != ""
			if list {
				continuation += strings.Repeat(" ", utf8.RuneCountInString(prefix))
			}
			paragraph = strings.TrimSpace(strings.TrimPrefix(body, marker))
		} else {
			paragraph += " " + body
		}
	}
	flush()
	for len(output) > 0 && output[len(output)-1] == "" {
		output = output[:len(output)-1]
	}
	if len(output) == 0 {
		return ""
	}
	return strings.Join(output, "\n") + "\n"
}
