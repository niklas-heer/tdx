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
		"Set `color: #fff` or ``a `#b` c`` #css":   {"css"},
		"See [jump](#install) or [a](b#c 'd #e')":  {},
		"See https://x.y/a;#install, www.x.y/a;#b": {},
		"See https://x.y/Go_(game)#History #go":    {"go"},
		"cafe\u0301#menu [docs](https://x)#tag":    {"tag"},
		"a lone ` before #tag":                     {"tag"},
		"#start and #start again":                  {"start"},
		"[jump](foo(bar(baz))#dest) #ok":           {"ok"},
		"[a [b] c](<x y#dest>)#ok":                 {"ok"},
		"[jump](a(b #tag":                          {"tag"},
		"[a `#code` #label](x)":                    {"label"},
		"`` one #tag ` two":                        {"tag"},
		"\\`#tag\\`":                               {"tag"},
		"<a href=\"#top\">up</a> x <y #tag> z":     {"tag"},
	} {
		if got := ExtractTags(text); !slices.Equal(got, want) {
			t.Errorf("ExtractTags(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestFormattedLinkLabelKeepsItsText(t *testing.T) {
	for content, want := range map[string]string{
		"- [ ] [**bold** rest](https://x.y/a)": "[bold rest](https://x.y/a)",
		"- [ ] [`code` rest](https://x.y/a)":   "[`code` rest](https://x.y/a)",
		"- [ ] see [plain](https://x.y/a) #ok": "see [plain](https://x.y/a) #ok",
	} {
		if got := ParseMarkdown("# T\n\n" + content + "\n").Todos[0].Text; got != want {
			t.Errorf("%q became %q, want %q", content, got, want)
		}
	}
}

func TestCodeAndLinksKeepTheirMeaning(t *testing.T) {
	for _, text := range []string{
		"``a `#b` c``", "`` `#x` ``", "```a``#b```", "`plain`",
		"[jump](foo(bar(baz))#dest)", "[jump](<a b#dest>)", "[jump](<a(b#dest>)",
	} {
		first := ParseMarkdown("- [ ] " + text + "\n").Todos[0]
		if len(first.Tags) != 0 {
			t.Errorf("%q has tags %q", text, first.Tags)
		}
		if again := ParseMarkdown("- [ ] " + first.Text + "\n").Todos[0]; again.Text != first.Text {
			t.Errorf("%q became %q, then %q", text, first.Text, again.Text)
		}
		if spans := ScanInline(first.Text); len(spans) != 1 || spans[0].End != len(first.Text) {
			t.Errorf("%q: found %v in %q", text, spans, first.Text)
		}
	}
}
