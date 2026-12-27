package markdown

import (
	"regexp"
	"strings"
	"time"
)

// dueRegex matches due date markers like @due(2025-11-24)
// Format: @due(YYYY-MM-DD)
var dueRegex = regexp.MustCompile(`@due\((\d{4}-\d{2}-\d{2})\)`)

// ExtractDueDate extracts the due date from todo text.
// Returns nil if no due date is set or if the date is invalid.
// If multiple due dates exist, returns the earliest one.
// The returned time stands for a calendar date, not a moment: use its year,
// month and day.
func ExtractDueDate(text string) *time.Time {
	if !strings.ContainsRune(text, '@') {
		return nil
	}
	matches := dueRegex.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return nil
	}

	var earliestDate *time.Time
	for _, match := range matches {
		if len(match) > 1 {
			dateStr := match[1]
			// UTC, because some local days have no midnight.
			parsedDate, err := time.Parse("2006-01-02", dateStr)
			if err == nil {
				if earliestDate == nil || parsedDate.Before(*earliestDate) {
					earliestDate = &parsedDate
				}
			}
		}
	}

	return earliestDate
}

// dayNumber counts calendar days, so that clock changes cannot shift a date.
func dayNumber(t time.Time) int64 {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / (24 * 60 * 60)
}

// DaysUntil returns how many calendar days lie between today and the due date.
// It is negative for a date in the past.
func DaysUntil(dueDate time.Time) int {
	return int(dayNumber(dueDate) - dayNumber(time.Now()))
}

// IsOverdue checks if the due date is before today (start of day)
func IsOverdue(dueDate *time.Time) bool {
	return dueDate != nil && DaysUntil(*dueDate) < 0
}

// IsDueToday checks if the due date is today
func IsDueToday(dueDate *time.Time) bool {
	return dueDate != nil && DaysUntil(*dueDate) == 0
}

// IsDueSoon checks if the due date is within the next N days (not including today, not overdue)
func IsDueSoon(dueDate *time.Time, days int) bool {
	if dueDate == nil {
		return false
	}
	until := DaysUntil(*dueDate)
	return until > 0 && until <= days
}

// Todo helper methods

// IsOverdue checks if this todo is overdue
func (t *Todo) IsOverdue() bool {
	return IsOverdue(t.DueDate)
}

// IsDueToday checks if this todo is due today
func (t *Todo) IsDueToday() bool {
	return IsDueToday(t.DueDate)
}

// IsDueSoon checks if this todo is due within the next N days
func (t *Todo) IsDueSoon(days int) bool {
	return IsDueSoon(t.DueDate, days)
}

// HasDueDateFilter checks if this todo matches the due date filter
// filterType can be: "overdue", "today", "week", "all", or empty (matches all)
func (t *Todo) HasDueDateFilter(filterType string) bool {
	switch filterType {
	case "":
		return true // No filter means match all
	case "all":
		return t.DueDate != nil // Has any due date
	case "overdue":
		return t.IsOverdue()
	case "today":
		return t.IsDueToday()
	case "week":
		return t.IsDueToday() || t.IsDueSoon(7)
	default:
		return true
	}
}

// HasAnyDueDateFilter checks if a todo matches any of the specified due date filters
func (t *Todo) HasAnyDueDateFilter(filters []string) bool {
	if len(filters) == 0 {
		return true // No filter means match all
	}
	for _, filter := range filters {
		if t.HasDueDateFilter(filter) {
			return true
		}
	}
	return false
}
