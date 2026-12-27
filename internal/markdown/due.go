package markdown

import (
	"math"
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
// The returned time is in local timezone at midnight.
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
			// Parse in local timezone to ensure correct date comparisons
			parsedDate, err := time.ParseInLocation("2006-01-02", dateStr, time.Local)
			if err == nil {
				if earliestDate == nil || parsedDate.Before(*earliestDate) {
					earliestDate = &parsedDate
				}
			}
		}
	}

	return earliestDate
}

// startOfDay returns the start of day (midnight) for the given time in local timezone
func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

// DaysUntil returns how many calendar days lie between today and the due date.
// It is negative for a date in the past.
func DaysUntil(dueDate time.Time) int {
	// Round, because a day with a clock change has 23 or 25 hours.
	return int(math.Round(startOfDay(dueDate).Sub(startOfDay(time.Now())).Hours() / 24))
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
