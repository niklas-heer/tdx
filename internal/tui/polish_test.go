package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/niklas-heer/tdx/internal/markdown"
)

func openTestFile(t *testing.T, content string) (Model, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "todo.md")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	fm, err := markdown.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return New(path, fm, false, false, -1, testConfig(), testStyles(), ""), path
}

func manyTasks(n int) string { return "# T\n\n" + strings.Repeat("- [ ] task\n", n) }

func TestCountsWithZeros(t *testing.T) {
	for keys, want := range map[string]int{"10j": 10, "20j10k": 10, "105j": 105, "j0j": 2, "99999999999999999999j": 119} {
		m, _ := openTestFile(t, manyTasks(120))
		m.ProcessPipedInput([]byte(keys))
		if m.SelectedIndex != want {
			t.Errorf("%s selected %d, want %d", keys, m.SelectedIndex, want)
		}
	}
}

func TestUndoSkipsEditsThatChangedNothing(t *testing.T) {
	// Tab cannot indent the first task, and Enter keeps the edited text as it was.
	m, path := openTestFile(t, "- [ ] one\n- [ ] two\n")
	m.ProcessPipedInput([]byte(" \te\ru"))
	got, _ := os.ReadFile(path)
	if string(got) != "- [ ] one\n- [ ] two\n" {
		t.Fatalf("one undo should reopen the task:\n%s", got)
	}
}

func TestReloadKeepsTheSelectedTask(t *testing.T) {
	for name, tt := range map[string]struct {
		disk string
		want int
	}{
		"tasks added above": {"- [ ] new\n- [ ] newer\n- [ ] one\n- [ ] two\n- [ ] three\n", 4},
		"file got shorter":  {"- [ ] one\n", 0},
	} {
		t.Run(name, func(t *testing.T) {
			m, path := openTestFile(t, "- [ ] one\n- [ ] two\n- [ ] three\n")
			m.SelectedIndex = 2
			if err := os.WriteFile(path, []byte(tt.disk), 0o600); err != nil {
				t.Fatal(err)
			}
			m.reloadIfChanged()
			if m.SelectedIndex != tt.want {
				t.Fatalf("selected %d, want %d", m.SelectedIndex, tt.want)
			}
			m.ProcessPipedInput([]byte("nadded\r"))
			if got, _ := os.ReadFile(path); !strings.Contains(string(got), "added") {
				t.Fatalf("could not add a task after the reload: %v", m.Err)
			}
		})
	}
}

func TestFilterMovesSelectionToVisibleTask(t *testing.T) {
	m, _ := openTestFile(t, "- [ ] one\n- [ ] two #api !p1 @due(2020-01-01)\n")
	for _, keys := range []string{"t ", "p ", "D "} {
		m.SelectedIndex = 0
		m.FilteredTags, m.FilteredPriorities, m.FilteredDueDate = nil, nil, ""
		m.ProcessPipedInput([]byte(keys))
		if m.SelectedIndex != 1 {
			t.Errorf("%q left the hidden task selected", keys)
		}
	}
}

func TestSearchKeepsDocumentOrderForEqualMatches(t *testing.T) {
	m, _ := openTestFile(t, "- [ ] xx a yy b\n- [ ] xx a yy b\n- [ ] ab\n- [ ] xx a yy b\n")
	m.ProcessPipedInput([]byte("/ab"))
	for i := 2; i < len(m.SearchResults); i++ {
		if m.SearchResults[i] < m.SearchResults[i-1] {
			t.Fatalf("equal matches are out of order: %v", m.SearchResults)
		}
	}
}

func TestColorizeTagsLeavesEscapesAlone(t *testing.T) {
	mark := func(s string) string { return "<" + s + ">" }
	link := "\x1b]8;;https://x.y/a#b\x1b\\docs\x1b]8;;\x1b\\"
	for text, want := range map[string]string{
		"see " + link + " #docs":            "see " + link + " <#docs>",
		"\x1b[38;2;1;2;3m#Übung done\x1b[m": "\x1b[38;2;1;2;3m<#Übung> done\x1b[m",
		"https://x.y/#top #a":               "https://x.y/#top <#a>",
	} {
		if got := ColorizeTags(text, mark); got != want {
			t.Errorf("ColorizeTags(%q)\n got %q\nwant %q", text, got, want)
		}
	}
}
