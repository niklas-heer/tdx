package tui

import (
	"strings"

	"github.com/niklas-heer/tdx/internal/markdown"
)

// replaceDocument shows a newer version of the open file. The cursor stays on
// the same task and section, so that the next key does not act on another one.
func (m *Model) replaceDocument(next *markdown.FileModel) {
	tasks, sections := documentKeys(&m.FileModel)
	nextTasks, nextSections := documentKeys(next)
	m.SelectedIndex = follow(tasks, nextTasks, m.SelectedIndex)
	m.SectionCursor = follow(sections, nextSections, m.SectionCursor)
	m.FileModel = *next
	m.RefreshAvailableTags()
	m.InvalidateHeadingsCache()
	m.clearSections()
}

// documentKeys names each task and heading by its text and everything above it,
// which tells apart equal tasks in different sections or under different parents.
func documentKeys(fm *markdown.FileModel) (tasks, sections []string) {
	const heading, child = "\x00", "\x01"
	tasks = make([]string, len(fm.Todos))
	var path []markdown.Heading
	var section string
	headings := fm.GetHeadings()
	enter := func(before int) {
		for ; len(sections) < len(headings) && headings[len(sections)].BeforeTodoIndex <= before; sections = append(sections, section) {
			next := headings[len(sections)]
			for len(path) > 0 && path[len(path)-1].Level >= next.Level {
				path = path[:len(path)-1]
			}
			path = append(path, next)
			var b strings.Builder
			for _, h := range path {
				b.WriteString(h.Text + heading)
			}
			section = b.String()
		}
	}
	for i, todo := range fm.Todos {
		enter(i)
		above := section
		if todo.ParentIndex >= 0 && todo.ParentIndex < i {
			above = tasks[todo.ParentIndex]
		}
		tasks[i] = above + child + todo.Text
	}
	enter(len(fm.Todos))
	return tasks, sections
}

// follow returns where the selected entry of old is in next. Entries outside
// the changed part keep their place. Inside it the entry is found by its key,
// or by its own text if it moved elsewhere. Otherwise the cursor stays put.
func follow(old, next []string, selected int) int {
	if len(next) == 0 {
		return 0
	}
	if selected < 0 || selected >= len(old) {
		return min(max(selected, 0), len(next)-1)
	}
	shorter := min(len(old), len(next))
	start := 0
	for start < shorter && old[start] == next[start] {
		start++
	}
	if selected < start {
		return selected
	}
	same := 0
	for same < shorter-start && old[len(old)-1-same] == next[len(next)-1-same] {
		same++
	}
	if selected >= len(old)-same {
		return selected + len(next) - len(old)
	}
	changed := next[start : len(next)-same]

	// The nth of several equal entries is still the nth.
	earlier, found := 0, -1
	for _, key := range old[start:selected] {
		if key == old[selected] {
			earlier++
		}
	}
	for i, key := range changed {
		if key == old[selected] {
			found = start + i
			if earlier == 0 {
				break
			}
			earlier--
		}
	}
	if found >= 0 {
		return found
	}
	if text := ownText(old[selected]); len(withText(old, text)) == 1 {
		if moved := withText(next, text); len(moved) == 1 {
			return moved[0]
		}
	}
	return min(start+min(selected-start, max(0, len(changed)-1)), len(next)-1)
}

func ownText(key string) string { return key[strings.LastIndexByte(key, '\x01')+1:] }

func withText(keys []string, text string) (at []int) {
	for i, key := range keys {
		if ownText(key) == text {
			at = append(at, i)
		}
	}
	return at
}
