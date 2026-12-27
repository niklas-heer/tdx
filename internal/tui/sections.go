package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/niklas-heer/tdx/internal/editor"
	"github.com/niklas-heer/tdx/internal/markdown"
)

// sectionBounds includes a heading's descendants, up to the next peer or ancestor.
func sectionBounds(headings []markdown.Heading, index, total int) (int, int) {
	if index < 0 || index >= len(headings) {
		return 0, 0
	}
	end := total
	for _, h := range headings[index+1:] {
		if h.Level <= headings[index].Level {
			end = h.BeforeTodoIndex
			break
		}
	}
	return headings[index].BeforeTodoIndex, end
}

func (m *Model) sectionAllowsTodo(index int) bool {
	headings := m.GetHeadings()
	if m.SectionFocus > 0 {
		start, end := sectionBounds(headings, m.SectionFocus-1, len(m.FileModel.Todos))
		if index < start || index >= end {
			return false
		}
	}
	for section, folded := range m.FoldedSections {
		if !folded {
			continue
		}
		start, end := sectionBounds(headings, section, len(m.FileModel.Todos))
		if index >= start && index < end {
			return false
		}
	}
	return true
}

func (m *Model) openSections() {
	m.SectionsMode = true
	m.SectionCursor = 0
	for i, h := range m.GetHeadings() {
		if h.BeforeTodoIndex <= m.SelectedIndex {
			m.SectionCursor = i
		}
	}
	if m.SectionFocus > 0 {
		m.SectionCursor = m.SectionFocus - 1
	}
}

// sameHeadings reports whether two documents have the same section outline.
func sameHeadings(a, b []markdown.Heading) bool {
	return slices.EqualFunc(a, b, func(x, y markdown.Heading) bool {
		return x.Level == y.Level && x.Text == y.Text
	})
}

func (m *Model) clearSections() {
	m.SectionFocus = 0
	m.FoldedSections = nil
	m.InvalidateDocumentTree()
	m.adjustSelectionForFilter()
}

func (m *Model) focusSection(index int) {
	if index < 0 || index >= len(m.GetHeadings()) {
		return
	}
	m.SectionFocus = index + 1
	m.FoldedSections = nil
	m.ShowHeadings = true
	m.SectionsMode = false
	m.InvalidateDocumentTree()
	m.adjustSelectionForFilter()
}

func (m *Model) startHeadingInput(mode string) {
	if m.ReadOnly {
		m.Err = fmt.Errorf("read-only file: section editing is disabled")
		return
	}
	headings := m.GetHeadings()
	if mode == "rename" && len(headings) == 0 {
		return
	}
	if mode == "child" && len(headings) > 0 && headings[m.SectionCursor].Level == 6 {
		m.Err = fmt.Errorf("level 6 headings cannot have a subsection")
		return
	}
	m.HeadingInput = mode
	m.InputBuffer = ""
	if mode == "rename" {
		m.InputBuffer = headings[m.SectionCursor].Text
	}
	m.CursorPos = len(m.InputBuffer)
}

func (m Model) handleSectionsKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	headings := m.GetHeadings()
	switch msg.String() {
	case "esc", "s":
		m.SectionsMode = false
	case "down", "j":
		m.SectionCursor = min(m.SectionCursor+1, max(0, len(headings)-1))
	case "up", "k":
		m.SectionCursor = max(0, m.SectionCursor-1)
	case "home", "g":
		m.SectionCursor = 0
	case "end", "G":
		m.SectionCursor = max(0, len(headings)-1)
	case "enter":
		m.focusSection(m.SectionCursor)
	case "a":
		m.clearSections()
		m.SectionsMode = false
	case "space":
		if len(headings) > 0 {
			if m.FoldedSections == nil {
				m.FoldedSections = make(map[int]bool)
			}
			if m.FoldedSections[m.SectionCursor] {
				delete(m.FoldedSections, m.SectionCursor)
			} else {
				m.FoldedSections[m.SectionCursor] = true
			}
			m.InvalidateDocumentTree()
			m.adjustSelectionForFilter()
		}
	case "e":
		m.startHeadingInput("rename")
	case "n":
		m.startHeadingInput("sibling")
	case "N":
		m.startHeadingInput("child")
	}
	return m, nil
}

func (m Model) handleHeadingInput(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.HeadingInput = ""
		m.InputBuffer = ""
		m.CursorPos = 0
	case "enter":
		if strings.TrimSpace(m.InputBuffer) == "" {
			return m, nil
		}
		if m.ReadOnly {
			m.Err = fmt.Errorf("read-only file: section editing is disabled")
			return m, nil
		}
		// Record undo only for an edit that succeeds; a rejected one leaves the
		// document, the cursor and the history as they were.
		m.history.Begin(&m.FileModel)
		headings := m.GetHeadings()
		index := m.SectionCursor
		if m.HeadingInput == "rename" {
			m.Err = m.applyAction(editor.Action{Kind: editor.RenameHeading, Index: index, Text: m.InputBuffer})
		} else {
			level := 1
			if index >= 0 && index < len(headings) {
				level = headings[index].Level
				if m.HeadingInput == "child" {
					level++
				}
			} else {
				index = -1
			}
			var cursor int
			if cursor, m.Err = editor.Apply(&m.FileModel, editor.Action{Kind: editor.CreateHeading, Index: index, Level: level, Text: m.InputBuffer}); m.Err == nil {
				m.SectionCursor = cursor
			}
		}
		if m.Err != nil {
			m.history.Cancel(&m.FileModel)
			return m, nil
		}
		m.history.CommitChange(&m.FileModel)
		m.HeadingInput = ""
		m.InputBuffer = ""
		m.CursorPos = 0
		m.InvalidateHeadingsCache()
		m.clearSections()
		m.writeIfPersist()
	default:
		return m.handleInputKey(msg)
	}
	return m, nil
}

func (m Model) renderSections() string {
	styles := m.Styles()
	headings := m.GetHeadings()
	var rows []string
	if len(headings) == 0 {
		rows = append(rows, "No sections yet. Press n to create one.")
	}
	for i, h := range headings {
		first, last := sectionBounds(headings, i, len(m.FileModel.Todos))
		done := 0
		for _, todo := range m.FileModel.Todos[first:last] {
			if todo.Checked {
				done++
			}
		}
		marker := "  "
		if i == m.SectionCursor {
			marker = "➜ "
		}
		fold := "▾"
		if m.FoldedSections[i] {
			fold = "▸"
		}
		title := fmt.Sprintf("%s%s%s %s  %d/%d done", marker, strings.Repeat("  ", h.Level-1), fold, h.Text, done, last-first)
		if m.TermWidth > 4 {
			title = ansi.Truncate(title, m.TermWidth-4, "…")
		}
		if i == m.SectionCursor {
			title = styles.Cyan(title)
		}
		rows = append(rows, title)
	}

	var footer strings.Builder
	if m.HeadingInput != "" {
		label := "New section"
		switch m.HeadingInput {
		case "rename":
			label = "Rename section"
		case "child":
			label = "New subsection"
		}
		footer.WriteString("\n" + label + ": " + m.InputBuffer[:m.CursorPos] + lipgloss.NewStyle().Reverse(true).Render(" ") + m.InputBuffer[m.CursorPos:] + "\n")
		footer.WriteString(styles.Dim("enter save · esc cancel"))
	} else {
		footer.WriteString("\n" + styles.Dim("↑/↓ select · enter focus · space fold · a all tasks · esc close"))
		if !m.ReadOnly {
			footer.WriteString("\n" + styles.Dim("e rename · n new section · N new subsection"))
		}
	}
	if m.Err != nil {
		footer.WriteString("\n" + m.Err.Error())
	}

	const headerRows = 2 // "Sections" and a blank row
	if height := m.frameHeight(); height > 0 {
		available := max(1, height-headerRows-strings.Count(footer.String(), "\n")-1)
		rows = viewport(rows, m.SectionCursor, available, styles.Dim("↑ more sections"), styles.Dim("↓ more sections"))
	}
	return styles.Cyan("Sections") + "\n\n" + strings.Join(rows, "\n") + "\n" + footer.String() + "\n"
}
