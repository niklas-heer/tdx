package markdown

import (
	"slices"
	"testing"
)

func TestExtractTagsUnicodeAndLinks(t *testing.T) {
	for text, want := range map[string][]string{
		"Lernen #Übung #größe #日本語":                {"Übung", "größe", "日本語"},
		"Read [docs](https://x.y/a#install) #docs": {"docs"},
		"See https://x.y/#top and https://x.y/a#b": {},
		"Use `#fff` in C# or F#":                   {},
		"(#a) #b, #c-d_e; tags:#f":                 {"a", "b", "c-d_e", "f"},
		"#start and #start again":                  {"start"},
	} {
		if got := ExtractTags(text); !slices.Equal(got, want) {
			t.Errorf("ExtractTags(%q) = %q, want %q", text, got, want)
		}
	}
}
