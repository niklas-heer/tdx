package markdown

import (
	"bytes"
	"regexp"
	"strings"
)

// InlineSpan is a code span, link or HTML tag in a task's text. All positions
// are byte offsets into the text.
type InlineSpan struct {
	Kind       InlineKind
	Start, End int
	// Text holds the code without its backticks, or the label of a link.
	Text [2]int
	// Destination of a link, without the optional angle brackets.
	Destination [2]int
}

// InlineKind says what an InlineSpan is.
type InlineKind int

const (
	InlineCode InlineKind = iota
	InlineLink
	InlineHTML // An HTML tag or an <https://address>.
)

var htmlRegex = regexp.MustCompile(`^<(?:[A-Za-z][A-Za-z0-9-]*(?:\s+[A-Za-z_:][\w.:-]*(?:\s*=\s*(?:[^\s"'=<>` + "`" + `]+|'[^']*'|"[^"]*"))?)*\s*/?|/[A-Za-z][A-Za-z0-9-]*\s*|[A-Za-z][A-Za-z0-9+.-]{1,31}:[^\s<>]*)>`)

// ScanInline finds the code spans, links and HTML tags in text by the rules of
// CommonMark. Spans inside a link label come before the link itself.
func ScanInline(text string) []InlineSpan {
	if !strings.ContainsAny(text, "`[<") {
		return nil
	}
	var spans []InlineSpan
	var brackets []int // Positions of [ that may still open a link.
	unclosed := map[int]bool{}
	for i := 0; i < len(text); {
		switch text[i] {
		case '\\':
			i++
			if i < len(text) && isPunctuation(text[i]) {
				i++
			}
		case '`':
			n := backtickRun(text[i:])
			end := -1
			if !unclosed[n] {
				end = closingBackticks(text, i+n, n)
				unclosed[n] = end < 0
			}
			if end < 0 {
				i += n
				continue
			}
			start, stop := i+n, end-n
			if code := text[start:stop]; len(code) > 2 && code[0] == ' ' && code[len(code)-1] == ' ' && strings.Trim(code, " ") != "" {
				start, stop = start+1, stop-1
			}
			spans = append(spans, InlineSpan{Kind: InlineCode, Start: i, End: end, Text: [2]int{start, stop}})
			i = end
		case '<':
			tag := htmlRegex.FindString(text[i:])
			if tag == "" {
				i++
				continue
			}
			spans = append(spans, InlineSpan{Kind: InlineHTML, Start: i, End: i + len(tag)})
			i += len(tag)
		case '[':
			brackets = append(brackets, i)
			i++
		case ']':
			i++
			if len(brackets) == 0 {
				continue
			}
			open := brackets[len(brackets)-1]
			brackets = brackets[:len(brackets)-1]
			if destination, end, ok := linkTail(text, i); ok {
				spans = append(spans, InlineSpan{Kind: InlineLink, Start: open, End: end, Text: [2]int{open + 1, i - 1}, Destination: destination})
				brackets = nil // A link cannot contain another link.
				i = end
			}
		default:
			i++
		}
	}
	return spans
}

func backtickRun(s string) int { return len(s) - len(strings.TrimLeft(s, "`")) }

// closingBackticks returns the end of the next run of exactly n backticks.
func closingBackticks(text string, from, n int) int {
	for i := from; i < len(text); {
		next := strings.IndexByte(text[i:], '`')
		if next < 0 {
			break
		}
		i += next
		run := backtickRun(text[i:])
		i += run
		if run == n {
			return i
		}
	}
	return -1
}

// linkTail reads the (destination "title") that follows a link label.
func linkTail(text string, i int) (destination [2]int, end int, ok bool) {
	if i >= len(text) || text[i] != '(' {
		return destination, 0, false
	}
	i = skipSpace(text, i+1)
	if i < len(text) && text[i] == '<' {
		length := bracketedDestination(text[i+1:])
		if length < 0 {
			return destination, 0, false
		}
		destination = [2]int{i + 1, i + 1 + length}
		i += length + 2
	} else {
		length := bareDestination(text[i:])
		destination = [2]int{i, i + length}
		i += length
	}
	afterSpace := skipSpace(text, i)
	if afterSpace > i && afterSpace < len(text) && strings.IndexByte(`"'(`, text[afterSpace]) >= 0 {
		closer := text[afterSpace]
		if closer == '(' {
			closer = ')'
		}
		stop := indexUnescaped(text, afterSpace+1, closer)
		if stop < 0 {
			return destination, 0, false
		}
		afterSpace = skipSpace(text, stop+1)
	}
	if afterSpace >= len(text) || text[afterSpace] != ')' {
		return destination, 0, false
	}
	return destination, afterSpace + 1, true
}

// bareDestination returns the length of the link destination at the start of s:
// no spaces, and every parenthesis in a pair.
func bareDestination(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s) && isPunctuation(s[i+1]):
			i++
		case c <= ' ' || c == 0x7f:
			return i
		case c == '(':
			depth++
		case c == ')':
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return len(s)
}

// bracketedDestination returns the length of a destination up to its >, or -1.
func bracketedDestination(s string) int {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if i+1 < len(s) && isPunctuation(s[i+1]) {
				i++
			}
		case '\n', '\r':
			return -1
		case '>':
			return i
		}
	}
	return -1
}

func indexUnescaped(s string, from int, want byte) int {
	for i := from; i < len(s); i++ {
		if s[i] == want {
			return i
		}
		if s[i] == '\\' && i+1 < len(s) && isPunctuation(s[i+1]) {
			i++
		}
	}
	return -1
}

func skipSpace(s string, i int) int {
	for i < len(s) && strings.IndexByte(" \t\r\n", s[i]) >= 0 {
		i++
	}
	return i
}

func isPunctuation(c byte) bool {
	return c >= '!' && c <= '/' || c >= ':' && c <= '@' || c >= '[' && c <= '`' || c >= '{' && c <= '~'
}

// writeCodeSpan writes code between more backticks than it contains.
func writeCodeSpan(buf *bytes.Buffer, code string) {
	longest := 0
	for i := 0; i < len(code); i++ {
		if run := backtickRun(code[i:]); run > 0 {
			longest = max(longest, run)
			i += run
		}
	}
	fence := strings.Repeat("`", longest+1)
	pad := ""
	if code != "" && (code[0] == '`' || code[len(code)-1] == '`' ||
		code[0] == ' ' && code[len(code)-1] == ' ' && strings.Trim(code, " ") != "") {
		pad = " "
	}
	buf.WriteString(fence + pad + code + pad + fence)
}

// writeDestination writes a link destination, in angle brackets if it needs them.
func writeDestination(buf *bytes.Buffer, destination []byte) {
	text := string(destination)
	if text != "" && (text[0] == '<' || bareDestination(text+")") != len(text)) {
		buf.WriteString("<" + text + ">")
		return
	}
	buf.Write(destination)
}
