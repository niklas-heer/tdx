package markdown

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	// tagRegex matches hashtags: letters and digits of any script, dash, underscore.
	tagRegex = regexp.MustCompile(`#([\p{L}\p{M}\p{N}_-]+)`)
	// addressRegex matches web addresses. They hold no tags.
	addressRegex = regexp.MustCompile(`(?:\w[\w+.-]*://|www\.)[^\s<>]+`)
)

// FindTags returns the byte ranges of the hashtags in text. A # inside a word,
// a web address, a link destination or a code span, such as
// https://example.com/page#part, C# or `#fff`, does not start a tag.
func FindTags(text string) [][2]int {
	if !strings.ContainsRune(text, '#') {
		return nil
	}
	// Blank what holds no tags, keeping every position.
	prose := []byte(text)
	blank := func(start, end int) {
		for i := start; i < end; i++ {
			prose[i] = ' '
		}
	}
	for _, span := range ScanInline(text) {
		if span.Kind == InlineLink {
			blank(span.Text[1], span.End)
		} else {
			blank(span.Start, span.End)
		}
	}
	for _, address := range addressRegex.FindAllIndex(prose, -1) {
		blank(address[0], address[1])
	}
	var tags [][2]int
	for _, match := range tagRegex.FindAllIndex(prose, -1) {
		before, _ := utf8.DecodeLastRune(prose[:match[0]])
		if match[0] > 0 && (unicode.In(before, unicode.L, unicode.M, unicode.N) || strings.ContainsRune("/_-.?=&%#+", before)) {
			continue
		}
		tags = append(tags, [2]int{match[0], match[1]})
	}
	return tags
}

// ExtractTags extracts all tags from todo text
// Tags are hashtags like #urgent #backend
func ExtractTags(text string) []string {
	tags := []string{}
	for _, match := range FindTags(text) {
		if tag := text[match[0]+1 : match[1]]; !slices.Contains(tags, tag) {
			tags = append(tags, tag)
		}
	}
	return tags
}

// HasTag checks if a todo has a specific tag
func (t *Todo) HasTag(tag string) bool {
	for _, todoTag := range t.Tags {
		if strings.EqualFold(todoTag, tag) {
			return true
		}
	}
	return false
}

// HasAnyTag checks if a todo has any of the specified tags
func (t *Todo) HasAnyTag(tags []string) bool {
	if len(tags) == 0 {
		return true // No filter means match all
	}
	for _, tag := range tags {
		if t.HasTag(tag) {
			return true
		}
	}
	return false
}

// GetAllTags returns all unique tags from a list of todos, sorted alphabetically
func GetAllTags(todos []Todo) []string {
	tagSet := make(map[string]bool)
	for _, todo := range todos {
		for _, tag := range todo.Tags {
			tagSet[tag] = true
		}
	}

	tags := make([]string, 0, len(tagSet))
	for tag := range tagSet {
		tags = append(tags, tag)
	}

	// Sort tags alphabetically for deterministic ordering
	sort.Strings(tags)
	return tags
}
