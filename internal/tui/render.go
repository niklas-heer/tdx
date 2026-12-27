package tui

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"
	"github.com/niklas-heer/tdx/internal/markdown"
	"github.com/niklas-heer/tdx/internal/util"
)

// Pre-compiled regexes for inline code rendering (performance optimization)
var (
	priorityRe = regexp.MustCompile(`!p(\d+)`)
	dueRe      = regexp.MustCompile(`@due\((\d{4}-\d{2}-\d{2})\)`)
)

// RenderTaskText shows a task's links, code, tags, priorities and due dates.
func RenderTaskText(text string, checked bool, styles *StyleFuncsType) string {
	tags := markdown.FindTags(text)
	mark := func(s string) string {
		s = ColorizePriorities(s, styles.PriorityHigh, styles.PriorityMedium, styles.PriorityLow)
		return ColorizeDueDates(s, styles.DueUrgent, styles.DueSoon, styles.DueFuture)
	}
	// span renders text[start:end] in one style, except for the tags in it.
	span := func(start, end int, style func(string) string) string {
		var b strings.Builder
		for _, tag := range tags {
			if tag[0] < start || tag[1] > end {
				continue
			}
			if start < tag[0] {
				b.WriteString(mark(style(text[start:tag[0]])))
			}
			b.WriteString(styles.Tag(text[tag[0]:tag[1]]))
			start = tag[1]
		}
		if start < end {
			b.WriteString(mark(style(text[start:end])))
		}
		return b.String()
	}
	plain := func(s string) string { return s }
	if checked {
		plain = styles.Magenta
	}

	var b strings.Builder
	last := 0
	for _, part := range linksAndCode(text) {
		b.WriteString(span(last, part.Start, plain))
		if part.Kind == markdown.InlineLink { // As an OSC 8 hyperlink.
			address := strings.ReplaceAll(text[part.Destination[0]:part.Destination[1]], " ", "%20")
			fmt.Fprintf(&b, "\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", address, span(part.Text[0], part.Text[1], styles.Cyan))
		} else {
			b.WriteString(mark(styles.Code(" " + text[part.Text[0]:part.Text[1]] + " ")))
		}
		last = part.End
	}
	b.WriteString(span(last, len(text), plain))
	return b.String()
}

// linksAndCode returns the links and code spans to style, in order. Code inside
// a link label belongs to the link. Links without a label or address stay text,
// and so do addresses with control characters, which would end the hyperlink.
func linksAndCode(text string) []markdown.InlineSpan {
	var parts []markdown.InlineSpan
	for _, span := range markdown.ScanInline(text) {
		if span.Kind == markdown.InlineHTML {
			continue
		}
		if span.Kind == markdown.InlineLink {
			address := text[span.Destination[0]:span.Destination[1]]
			if span.Text[0] == span.Text[1] || address == "" || strings.ContainsFunc(address, unicode.IsControl) {
				continue
			}
			for len(parts) > 0 && parts[len(parts)-1].Start > span.Start {
				parts = parts[:len(parts)-1]
			}
		}
		parts = append(parts, span)
	}
	return parts
}

// RenderHelp renders the help screen
func RenderHelp(version string, cyanStyle, dimStyle func(string) string) string {
	var b strings.Builder

	title := cyanStyle("tdx") + " " + dimStyle("v"+version)
	b.WriteString("\n  " + title + "\n\n")

	// Define columns: header and entries (key, description)
	type entry struct {
		key  string
		desc string
	}
	type column struct {
		header  string
		entries []entry
	}

	columns := []column{
		{
			header: "NAVIGATION",
			entries: []entry{
				{"j", "Down"},
				{"k", "Up"},
				{"5j", "Jump 5 down"},
				{"s", "Sections / projects"},
				{"S", "Show all sections"},
				{"/", "Search"},
				{"t", "Filter tags"},
				{"p", "Filter priority"},
				{"D", "Filter due date"},
			},
		},
		{
			header: "EDITING",
			entries: []entry{
				{"␣", "Toggle"},
				{"n", "New after"},
				{"N", "New at end"},
				{"e", "Edit"},
				{"d", "Delete"},
				{"c", "Copy"},
				{"m", "Move"},
				{"Tab", "Indent"},
				{"S-Tab", "Outdent"},
			},
		},
		{
			header: "OTHER",
			entries: []entry{
				{"u", "Undo"},
				{"r", "Recent files"},
				{":", "Commands"},
				{"?", "Help"},
				{"esc", "Quit"},
			},
		},
	}

	// Helper to get display width (proper unicode width)
	displayWidth := func(s string) int {
		return runewidth.StringWidth(s)
	}

	// Calculate max key width and max desc width per column
	keyWidths := make([]int, len(columns))
	descWidths := make([]int, len(columns))
	for i, col := range columns {
		for _, e := range col.entries {
			kw := displayWidth(e.key)
			dw := displayWidth(e.desc)
			if kw > keyWidths[i] {
				keyWidths[i] = kw
			}
			if dw > descWidths[i] {
				descWidths[i] = dw
			}
		}
	}

	// Calculate column widths: key + gap + desc + padding
	colWidths := make([]int, len(columns))
	for i, col := range columns {
		// Column width is max of: header width OR (keyWidth + 2 + descWidth)
		entryWidth := keyWidths[i] + 2 + descWidths[i]
		headerWidth := displayWidth(col.header)
		if entryWidth > headerWidth {
			colWidths[i] = entryWidth
		} else {
			colWidths[i] = headerWidth
		}
		// Add padding between columns
		colWidths[i] += 2
	}

	// Find max rows
	maxRows := 0
	for _, col := range columns {
		if len(col.entries) > maxRows {
			maxRows = len(col.entries)
		}
	}

	// Render header row with centered headers
	b.WriteString("  ")
	for i, col := range columns {
		header := col.header
		padding := colWidths[i] - displayWidth(header)
		leftPad := padding / 2
		rightPad := padding - leftPad
		b.WriteString(strings.Repeat(" ", leftPad) + cyanStyle(header) + strings.Repeat(" ", rightPad))
	}
	b.WriteString("\n")

	// Render entry rows
	for row := 0; row < maxRows; row++ {
		b.WriteString("  ")
		for i, col := range columns {
			if row < len(col.entries) {
				e := col.entries[row]
				// Pad key to max key width in this column
				keyPad := keyWidths[i] - displayWidth(e.key)
				content := cyanStyle(e.key) + strings.Repeat(" ", keyPad) + "  " + e.desc
				// Pad to column width
				visibleLen := keyWidths[i] + 2 + displayWidth(e.desc)
				padding := colWidths[i] - visibleLen
				b.WriteString(content + strings.Repeat(" ", padding))
			} else {
				b.WriteString(strings.Repeat(" ", colWidths[i]))
			}
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(dimStyle("  Press ") + cyanStyle("?") + dimStyle(" or ") + cyanStyle("esc") + dimStyle(" to close help"))

	return b.String()
}

// RenderTodoLine renders a single todo line with wrapping support
func RenderTodoLine(
	prefix string,
	text string,
	plainText string,
	isSearchMode bool,
	searchQuery string,
	isChecked bool,
	wordWrap bool,
	termWidth int,
	prefixWidth int,
	magentaStyle, cyanStyle, codeStyleFunc, dimStyle func(string) string,
) string {
	var b strings.Builder

	// Apply word wrap if enabled
	if wordWrap && termWidth > 0 {
		availWidth := termWidth - prefixWidth
		indent := strings.Repeat(" ", prefixWidth)

		// Wrap the STYLED text (which already has escape codes for links, code, tags)
		// This preserves rendering but may break across visual boundaries
		wrappedLines := util.WrapText(text, availWidth, indent)

		for i, line := range wrappedLines {
			if i == 0 {
				b.WriteString(prefix + line + "\n")
			} else {
				b.WriteString(line + "\n")
			}
		}
	} else {
		b.WriteString(prefix + text + "\n")
	}

	return b.String()
}

// ModeIndicator creates a styled mode indicator box
func ModeIndicator(icon, label string) string {
	// Use double space for wide emojis (like 🏷, 🔍) to align properly
	spacing := "  "
	return lipgloss.NewStyle().
		Background(lipgloss.Color("#3b4261")).
		Foreground(lipgloss.Color("#c0caf5")).
		Padding(0, 1).
		Render(icon + spacing + label)
}

// ColorizePriorities highlights priority markers (!p1, !p2, etc.) with appropriate colors
// p1 = high (critical), p2 = medium (high), p3/p4+ = low
func ColorizePriorities(text string, highStyle, mediumStyle, lowStyle func(string) string) string {
	return priorityRe.ReplaceAllStringFunc(text, func(match string) string {
		// Extract priority number
		submatch := priorityRe.FindStringSubmatch(match)
		if len(submatch) < 2 {
			return match
		}

		priority := 0
		_, _ = fmt.Sscanf(submatch[1], "%d", &priority)

		switch priority {
		case 1:
			return highStyle(match)
		case 2:
			return mediumStyle(match)
		default:
			return lowStyle(match)
		}
	})
}

// ColorizeDueDates highlights due date markers (@due(YYYY-MM-DD)) with appropriate colors
// based on urgency: overdue/today = urgent, soon (3 days) = soon, future = future
func ColorizeDueDates(text string, urgentStyle, soonStyle, futureStyle func(string) string) string {
	return dueRe.ReplaceAllStringFunc(text, func(match string) string {
		// Extract date string
		submatch := dueRe.FindStringSubmatch(match)
		if len(submatch) < 2 {
			return match
		}

		dateStr := submatch[1]
		dueDate, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return match
		}

		switch days := markdown.DaysUntil(dueDate); {
		case days <= 0:
			return urgentStyle(match)
		case days <= 3:
			return soonStyle(match)
		default:
			return futureStyle(match)
		}
	})
}
