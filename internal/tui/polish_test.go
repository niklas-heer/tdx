package tui

import (
	"fmt"
	"github.com/niklas-heer/tdx/internal/config"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/niklas-heer/tdx/internal/editor"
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

func numbered(text string, n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "- [ ] %s %d\n", text, i)
	}
	return b.String()
}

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

func TestTagsAreHighlightedWhereTheyAreFound(t *testing.T) {
	styles := defaultStyles()
	styles.Tag = func(s string) string { return "<" + s + ">" }
	styles.Magenta = func(s string) string { return "{" + s + "}" }
	link := func(url, text string) string { return "\x1b]8;;" + url + "\x1b\\" + text + "\x1b]8;;\x1b\\" }
	for text, want := range map[string]string{
		"see [docs](https://x.y/a#b) #docs": "see " + link("https://x.y/a#b", "docs") + " <#docs>",
		"[docs](https://x)#tag":             link("https://x", "docs") + "<#tag>",
		"[#tag](https://site)tail":          link("https://site", "<#tag>") + "tail",
		"`#fff` and `a: #fff` #css":         " #fff  and  a: #fff  <#css>",
		"https://x.y/#top #a":               "https://x.y/#top <#a>",
	} {
		if got := RenderTaskText(text, false, styles); got != want {
			t.Errorf("RenderTaskText(%q)\n got %q\nwant %q", text, got, want)
		}
	}
	if got := RenderTaskText("a #b c", true, styles); got != "{a }<#b>{ c}" {
		t.Errorf("a done task lost its color around the tag: %q", got)
	}
}

// Each sequence used to act on a task other than the one the cursor showed.
func TestKeysActOnTheSelectedTask(t *testing.T) {
	nested := "- [ ] Parent\n  - [ ] A\n  - [ ] B\n- [ ] Last\n"
	for name, tt := range map[string]struct{ content, keys, gone string }{
		"delete after a filtered search":   {"- [ ] alpha #x\n- [ ] beta #x\n- [ ] gamma #x\n", "t j/alpha\rd", "alpha"},
		"delete after outdenting":          {nested, "j\x1b[Zd", "A"},
		"delete after showing headings":    {"# H\n\n- [ ] one\n- [ ] two\n- [ ] three\n", ":show-headings\r:show-headings\rjj:show-headings\rd", "three"},
		"search does not pick hidden task": {"- [ ] one\n- [ ] two #x\n", "t /\rd", "two"},
	} {
		t.Run(name, func(t *testing.T) {
			m, path := openTestFile(t, tt.content)
			before, after, outdent := strings.Cut(tt.keys, "\x1b[Z")
			m.ProcessPipedInput([]byte(before))
			if outdent {
				next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
				m = next.(Model)
				m.ProcessPipedInput([]byte(after))
			}
			got, _ := os.ReadFile(path)
			if n := strings.Count(tt.content, "[ ]"); strings.Count(string(got), "[ ]") != n-1 || strings.Contains(string(got), "[ ] "+tt.gone) {
				t.Fatalf("%q should have deleted only %q:\n%s", tt.keys, tt.gone, got)
			}
		})
	}
}

func TestReloadKeepsEqualTasksApart(t *testing.T) {
	many := numbered("Task", 2499)
	const twice = "# Home\n\n- [ ] Pay\n\n# Work\n\n- [ ] Pay\n"
	for name, tt := range map[string]struct {
		before, after string
		at, want      int
	}{
		"renamed":           {twice, "# Home\n\n- [ ] Pay\n\n# Work\n\n- [ ] Pay Friday\n", 1, 1},
		"task added above":  {twice, "# Home\n\n- [ ] New\n- [ ] Pay\n\n# Work\n\n- [ ] Pay\n", 1, 2},
		"both ends changed": {twice, "# Home\n\n- [ ] New\n- [ ] Pay\n\n# Work\n\n- [ ] Pay\n- [ ] More\n", 1, 2},
		"moved to a section": {"# A\n\n- [ ] x\n- [ ] y\n\n# B\n\n- [ ] z\n",
			"# A\n\n- [ ] y\n\n# B\n\n- [ ] z\n- [ ] x\n", 0, 2},
		"added above and renamed":      {twice, "- [ ] New\n\n# Home\n\n- [ ] Pay\n\n# Work\n\n- [ ] Pay Friday\n", 1, 2},
		"added in section and renamed": {twice, "# Home\n\n- [ ] New\n- [ ] Pay\n\n# Work\n\n- [ ] Call\n- [ ] Pay Friday\n", 1, 3},
		"section renamed too":          {twice, "# New\n\n- [ ] Pay\n\n# Home\n\n- [ ] Pay\n\n# Works\n\n- [ ] Pay Friday\n", 1, 2},
		"subtask renamed": {"- [ ] Home\n  - [ ] Pay\n- [ ] Work\n  - [ ] Pay\n",
			"- [ ] New\n- [ ] Home\n  - [ ] Pay\n- [ ] Work\n  - [ ] Pay Friday\n", 3, 4},
		"renamed and added elsewhere": {"# Work\n\n- [ ] Start\n- [ ] Pay\n- [ ] End\n\n# Home\n\n- [ ] Walk\n",
			"# Work\n\n- [ ] Start\n- [ ] Pay Friday\n- [ ] End\n\n# Home\n\n- [ ] Walk\n- [x] Pay\n", 1, 1},
		"parents swapped": {"# A\n\n- [ ] Review 117\n  - [ ] db\n\n# B\n\n- [ ] Review 118\n  - [ ] ui\n",
			"# A\n\n- [ ] Review 118\n  - [ ] ui\n\n# B\n\n- [ ] Review 117\n  - [ ] db\n", 0, 2},
		"equal parents swapped": {"# A\n\n- [ ] Review\n  - [ ] db\n\n# B\n\n- [x] Review\n  - [x] ui\n",
			"# A\n\n- [x] Review\n  - [x] ui\n\n# B\n\n- [ ] Review\n  - [ ] db\n", 0, 2},
		"tasks swapped": {"# A\n\n- [ ] Review 117\n\n# B\n\n- [ ] Review 118\n", "# A\n\n- [ ] Review 118\n\n# B\n\n- [ ] Review 117\n", 0, 1},
		"moved with subtasks": {"# A\n\n- [ ] Pay\n  - [ ] rent\n\n# B\n\n- [ ] z\n",
			"# A\n\n- [ ] Pay Bob\n\n# B\n\n- [ ] z\n- [ ] Pay\n  - [ ] rent\n", 0, 2},
		"renamed and moved with subtasks": {"# A\n\n- [ ] x\n\n# B\n\n- [ ] Pay\n  - [ ] rent\n- [ ] z\n",
			"# A\n\n- [ ] Pay Friday\n  - [ ] rent\n- [ ] x\n\n# B\n\n- [ ] z\n", 1, 0},
		"large list with equal tasks":  {"- [ ] Start\n" + many + many + "- [ ] End\n", "- [ ] Begin\n" + many + many + "- [ ] End\n- [ ] Added\n", 105, 105},
		"first of two equal deleted":   {"- [x] Pay\n- [ ] Pay\n", "- [ ] Pay\n", 1, 0},
		"equal parents":                {"- [ ] P\n  - [ ] a\n- [ ] P\n  - [ ] b\n- [ ] z\n", "- [ ] P\n  - [ ] b\n- [ ] z\n", 2, 0},
		"last subtask deleted":         {"- [ ] a\n- [ ] P\n  - [ ] x\n- [ ] z\n", "- [ ] a\n- [ ] P\n- [ ] z\n", 2, 1},
		"only task in section deleted": {twice, "# Home\n\n- [ ] Pay\n\n# Work\n", 1, 0},
		"deleted":                      {"- [ ] a\n- [ ] b\n- [ ] c\n", "- [ ] a\n- [ ] c\n", 1, 1},
		"emptied":                      {"- [ ] a\n- [ ] b\n", "# Nothing\n", 1, 0},
	} {
		for _, command := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				m, path := openTestFile(t, tt.before)
				m.SelectedIndex = tt.at
				if err := os.WriteFile(path, []byte(tt.after), 0o600); err != nil {
					t.Fatal(err)
				}
				if command {
					m.ProcessPipedInput([]byte(":reload\r"))
				} else {
					m.reloadIfChanged()
				}
				if m.SelectedIndex != tt.want {
					t.Fatalf("selected %d, want %d (:reload %v)", m.SelectedIndex, tt.want, command)
				}
			})
		}
	}
}

func TestReloadWithSectionsOpen(t *testing.T) {
	m, path := openTestFile(t, "# One\n\n- [ ] a\n\n# Two\n\n- [ ] b\n")
	m.ProcessPipedInput([]byte("sG"))
	if err := os.WriteFile(path, []byte("# One\n\n- [ ] a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.reloadIfChanged()
	m.ProcessPipedInput([]byte("e"))
	if m.InputBuffer != "One" {
		t.Fatalf("renaming %q, want the remaining section", m.InputBuffer)
	}
}

func TestClearingAFilterSelectsAVisibleTask(t *testing.T) {
	m, _ := openTestFile(t, "- [ ] first !p1\n- [ ] second #home\n")
	m.ProcessPipedInput([]byte("jt p pc"))
	if !m.isTodoVisible(m.SelectedIndex) {
		t.Fatalf("task %d is selected but hidden", m.SelectedIndex)
	}
}

func TestSortingUnderAFilterSelectsAVisibleTask(t *testing.T) {
	m, path := openTestFile(t, "- [ ] plain\n- [ ] tagged #api !p1\n")
	m.ProcessPipedInput([]byte("t :sort-priority\r "))
	if got, _ := os.ReadFile(path); !strings.Contains(string(got), "[x] tagged") {
		t.Fatalf("the visible task was not selected:\n%s", got)
	}
}

func TestFailedEditsKeepUndoHistory(t *testing.T) {
	m, path := openTestFile(t, "- [ ] one\n- [ ] two\n")
	m.ProcessPipedInput([]byte(" " + strings.Repeat("\t", 2*editor.HistoryLimit) + "e\ru"))
	if got, _ := os.ReadFile(path); string(got) != "- [ ] one\n- [ ] two\n" {
		t.Fatalf("undo did not restore the task:\n%s", got)
	}
}

func TestReloadAppliesChangedSettings(t *testing.T) {
	m, path := openTestFile(t, "---\nword-wrap: true\n---\n- [ ] one\n- [x] two\n")
	m.WordWrap = false // Chosen in this session.
	for _, tt := range []struct {
		settings           string
		readOnly, headings bool
		visible            int
	}{
		{"word-wrap: true\nread-only: true\nshow-headings: true\nmax-visible: 3", true, true, 3},
		{"word-wrap: true", false, false, -1},
	} {
		if err := os.WriteFile(path, []byte("---\n"+tt.settings+"\n---\n- [ ] one\n- [x] two\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		m.reloadIfChanged()
		if m.ReadOnly != tt.readOnly || m.ShowHeadings != tt.headings || m.MaxVisibleOverride != tt.visible || m.WordWrap {
			t.Fatalf("%q: read-only %v, headings %v, visible %d, wrap %v", tt.settings, m.ReadOnly, m.ShowHeadings, m.MaxVisibleOverride, m.WordWrap)
		}
	}
	m.Config().Flags.ReadOnly, m.ReadOnly = true, true
	if err := os.WriteFile(path, []byte("---\nread-only: false\n---\n- [ ] one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if m.reloadIfChanged(); !m.ReadOnly {
		t.Fatal("a reload switched off the --read-only flag")
	}
}

func TestVersionRestoreIsOneUndoStep(t *testing.T) {
	const old = "- [ ] old\n"
	for snapshot, want := range map[string]string{old: "- [x] one\n- [ ] two\n", "- [x] one\n- [ ] two\n": "- [ ] one\n- [ ] two\n"} {
		m, path := openTestFile(t, "- [ ] one\n- [ ] two\n")
		m.ProcessPipedInput([]byte(" "))
		m.Config().ReadVersionFunc = func(string, int64) (string, error) { return snapshot, nil }
		m.VersionsList = []VersionInfo{{ID: 1}}
		restored, _ := m.restoreSelectedVersion()
		m = restored.(Model)
		m.ProcessPipedInput([]byte("u"))
		if got, _ := os.ReadFile(path); string(got) != want {
			t.Errorf("after restoring %q, undo gave %q, want %q", snapshot, got, want)
		}
	}
}

func TestEditsUnderAFilterKeepAVisibleSelection(t *testing.T) {
	for name, tt := range map[string]struct{ content, keys string }{
		"new task without the tag": {"- [ ] a #x\n- [ ] b\n", "t nplain\r"},
		"new task at the end":      {"- [ ] a #x\n- [ ] b\n", "t Nplain\r"},
		"check all":                {"- [x] a\n- [ ] b\n- [ ] c #x\n", ":filter-done\r:check-all\r:uncheck-all\r"},
		"move under a filter":      {"- [ ] a #x\n- [ ] b\n- [ ] c #x\n", "t mj\r"},
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := openTestFile(t, tt.content)
			m.ProcessPipedInput([]byte(tt.keys))
			if !m.isTodoVisible(m.SelectedIndex) {
				t.Fatalf("task %d is selected but hidden", m.SelectedIndex)
			}
		})
	}
}

func TestRenderedLinksAndCodeMatchTheTags(t *testing.T) {
	styles := testStyles()
	styles.Tag = func(s string) string { return "<tag:" + s + ">" }
	styles.Code = func(s string) string { return "<code:" + s + ">" }
	for text, want := range map[string]string{
		"`` one #tag `":        "`` one <tag:#tag> `",
		"``a `#b` c`` #d":      "<code: a `#b` c > <tag:#d>",
		"[link](a(b)#tag) x":   "\x1b]8;;a(b)#tag\x1b\\link\x1b]8;;\x1b\\ x",
		"[link](<a b>)":        "\x1b]8;;a%20b\x1b\\link\x1b]8;;\x1b\\",
		"[](a) and [b]() stay": "[](a) and [b]() stay",
		"[a](<file\x07abc>)":   "[a](<file\x07abc>)",
	} {
		if got := RenderTaskText(text, false, styles); got != want {
			t.Errorf("RenderTaskText(%q) = %q, want %q", text, got, want)
		}
	}
}

// Following the cursor must not make a large reload slow.
func BenchmarkReloadLargeFile(b *testing.B) {
	sections := func(prefix string) string {
		return strings.Repeat("\n# Section\n\n"+numbered(prefix+strings.Repeat(" description", 32), 125), 40)
	}
	for name, files := range map[string][2]string{
		"rewritten": {numbered("task", 5000), numbered("other", 5000)},
		"same text": {numbered("task", 5000), strings.Repeat("- [ ] task\n", 5000)},
		"sections":  {sections("old"), sections("new")},
	} {
		old, next := newOutline(markdown.ParseMarkdown(files[0])), newOutline(markdown.ParseMarkdown(files[1]))
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				matchOutlines(old, next)
			}
		})
	}
}

// A restored version, another file or a forced save may bring its own
// protection. No key may write to a protected file without :save.
func TestProtectionFollowsTheFile(t *testing.T) {
	const protected = "---\nread-only: true\n---\n- [ ] old\n"
	restore := func(m Model, snapshot string) Model {
		m.Config().ReadVersionFunc = func(string, int64) (string, error) { return snapshot, nil }
		m.VersionsList = []VersionInfo{{ID: 1}}
		next, _ := m.restoreSelectedVersion()
		return next.(Model)
	}
	check := func(t *testing.T, path, want string) {
		t.Helper()
		if got, _ := os.ReadFile(path); string(got) != want {
			t.Fatalf("the file is %q, want %q", got, want)
		}
	}
	t.Run("undo of a restore", func(t *testing.T) {
		m, path := openTestFile(t, "- [ ] A\n")
		m = restore(m, protected)
		m.ProcessPipedInput([]byte("u"))
		check(t, path, protected)
		m.ProcessPipedInput([]byte(":save\r"))
		check(t, path, "- [ ] A\n")
	})
	t.Run("undo of a restore in manual save", func(t *testing.T) {
		const open = "---\nread-only: false\n---\n- [ ] old\n"
		m, path := openTestFile(t, "- [ ] A\n")
		m.ProcessPipedInput([]byte(":manual-save\r "))
		m = restore(m, open)
		m.ProcessPipedInput([]byte("u"))
		check(t, path, open)
		if !m.FileModel.Todos[0].Checked {
			t.Fatal("undo lost the unsaved check")
		}
	})
	t.Run("forced restore", func(t *testing.T) {
		m, path := openTestFile(t, "- [ ] A\n")
		if err := os.WriteFile(path, []byte("- [ ] external\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		m = restore(m, protected)
		m.ConflictDiffMode = false // Dismissed.
		executeCommand(&m, "force-save")
		m.ProcessPipedInput([]byte(" "))
		check(t, path, protected)
	})
	t.Run("another file", func(t *testing.T) {
		m, path := openTestFile(t, "---\nread-only: false\n---\n- [ ] A\n")
		m.Config().Defaults.ReadOnly = true
		other := filepath.Join(filepath.Dir(path), "two.md")
		if err := os.WriteFile(other, []byte("- [ ] B\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		m.RecentFilesMode, m.RecentFiles = true, []config.RecentFile{{Path: other}}
		m.ProcessPipedInput([]byte("\r "))
		if m.FilePath != other || !m.ReadOnly {
			t.Fatalf("opened %q with manual save %v", m.FilePath, m.ReadOnly)
		}
		check(t, other, "- [ ] B\n")
	})
}

func TestSavedSectionsFromEarlierVersions(t *testing.T) {
	m, _ := openTestFile(t, "# [Work](workplan)\n\n# [Work](<work plan>)\n\n# ``a `b` c``\n\n# `a `` b` [`x` y](<a b>)\n")
	for i, old := range []string{"[Work](workplan)", "[Work](work plan)", "`a `b` c`", "`a `` b` [`x` y](a b)"} {
		if got := findSection(config.SectionRef{Path: []string{old}, Occurrence: 1}, m.sectionRefs(), m.sectionRefsAs(oldSpelling)); got != i {
			t.Errorf("%q is section %d, want %d in %v", old, got, i, m.sectionRefs())
		}
	}
	if got := findSection(config.SectionRef{Path: []string{"Gone"}, Occurrence: 1}, m.sectionRefs()); got != -1 {
		t.Errorf("found a missing section at %d", got)
	}
}
