// Package parser handles markdown parsing for Ganttdown task lists.
package parser

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ganttdown/ganttdown/internal/model"
)

// Parser parses markdown task lists into a Project structure.
type Parser struct {
	Warnings []string   // Warnings collected during parsing
	Verbose  bool       // Whether to collect detailed warnings
	Now      time.Time  // Current time for relative date calculations
}

// New creates a new Parser instance.
func New() *Parser {
	return &Parser{
		Warnings: make([]string, 0),
		Now:      time.Now(),
	}
}

// Regular expressions for parsing
var (
	// Matches # Title (h1 heading)
	titleRegex = regexp.MustCompile(`^#\s+(.+)$`)

	// Matches ## Section (h2 heading)
	sectionRegex = regexp.MustCompile(`^##\s+(.+)$`)

	// Matches GFM task list item: - [ ] or - [x]
	taskListRegex = regexp.MustCompile(`^-\s+\[([ xX])\]\s+(.+)$`)

	// Matches task ID at start: "1." or "1:"
	taskIDRegex = regexp.MustCompile(`^(\d+)[.:]\s*(.+)$`)

	// Matches @assignee
	assigneeRegex = regexp.MustCompile(`@(\w+)`)

	// Flexible assignee field identifiers
	assigneeFieldRegex = regexp.MustCompile(`(?i)^(?:by|assignee|assignees|owner|owners|who|responsible):\s*(.+)$`)

	// Matches date range with various formats
	// ISO: YYYY-MM-DD to YYYY-MM-DD
	dateRangeISORegex = regexp.MustCompile(`(\d{4}-\d{2}-\d{2})\s+to\s+(\d{4}-\d{2}-\d{2})`)
	// US: MM/DD/YYYY to MM/DD/YYYY
	dateRangeUSRegex = regexp.MustCompile(`(\d{1,2}/\d{1,2}/\d{4})\s+to\s+(\d{1,2}/\d{1,2}/\d{4})`)
	// European: DD.MM.YYYY to DD.MM.YYYY
	dateRangeEURegex = regexp.MustCompile(`(\d{1,2}\.\d{1,2}\.\d{4})\s+to\s+(\d{1,2}\.\d{1,2}\.\d{4})`)

	// Single date patterns (for start/end/due fields)
	singleDateISORegex = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	singleDateUSRegex  = regexp.MustCompile(`\d{1,2}/\d{1,2}/\d{4}`)
	singleDateEURegex  = regexp.MustCompile(`\d{1,2}\.\d{1,2}\.\d{4}`)

	// Relative date patterns
	relativeDaysRegex = regexp.MustCompile(`(?i)^\+?(\d+)d(?:ays?)?$`)
	relativeWeeksRegex = regexp.MustCompile(`(?i)^\+?(\d+)w(?:eeks?)?$`)

	// Flexible date field identifiers
	startDateFieldRegex = regexp.MustCompile(`(?i)^(?:start|starts|from|begin|begins):\s*(.+)$`)
	endDateFieldRegex   = regexp.MustCompile(`(?i)^(?:end|ends|to|due|deadline|finish|finishes):\s*(.+)$`)
	durationFieldRegex  = regexp.MustCompile(`(?i)^(?:duration|length|span):\s*(.+)$`)

	// Matches dependencies with flexible identifiers
	dependsRegex = regexp.MustCompile(`(?i)^(?:depends?|after|requires?|blocked.?by|waiting.?on|needs?):\s*(.+)$`)

	// Duration pattern: 3d, 2w, 1m
	durationRegex = regexp.MustCompile(`(?i)^(\d+)\s*(d|days?|w|weeks?|m|months?)$`)
)

// Parse reads markdown content and returns a Project structure.
func (p *Parser) Parse(r io.Reader) (*model.Project, error) {
	project := &model.Project{
		Sections: make([]model.Section, 0),
	}

	scanner := bufio.NewScanner(r)
	lineNum := 0
	var currentSection *model.Section

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmedLine := strings.TrimSpace(line)

		// Skip empty lines
		if trimmedLine == "" {
			continue
		}

		// Check for title (# Heading)
		if matches := titleRegex.FindStringSubmatch(trimmedLine); matches != nil {
			project.Title = strings.TrimSpace(matches[1])
			continue
		}

		// Check for section (## Heading)
		if matches := sectionRegex.FindStringSubmatch(trimmedLine); matches != nil {
			// Save current section if it exists
			if currentSection != nil {
				project.Sections = append(project.Sections, *currentSection)
			}
			currentSection = &model.Section{
				Name:  strings.TrimSpace(matches[1]),
				Tasks: make([]model.Task, 0),
			}
			continue
		}

		// Check for task list item
		if matches := taskListRegex.FindStringSubmatch(trimmedLine); matches != nil {
			task, err := p.parseTaskLine(matches[1], matches[2], lineNum)
			if err != nil {
				p.addWarning(lineNum, err.Error())
				continue
			}

			// Ensure we have a section
			if currentSection == nil {
				currentSection = &model.Section{
					Name:  "Tasks",
					Tasks: make([]model.Task, 0),
				}
			}

			currentSection.Tasks = append(currentSection.Tasks, *task)
			continue
		}
	}

	// Save the last section
	if currentSection != nil {
		project.Sections = append(project.Sections, *currentSection)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading input: %w", err)
	}

	// If no title was found, use a default
	if project.Title == "" {
		project.Title = "Project Timeline"
	}

	return project, nil
}

// parseTaskLine parses a single task line content.
func (p *Parser) parseTaskLine(checkbox, content string, lineNum int) (*model.Task, error) {
	task := &model.Task{
		Completed:    checkbox == "x" || checkbox == "X",
		Assignees:    make([]string, 0),
		Dependencies: make([]int, 0),
	}

	// Split by pipe delimiter
	parts := strings.Split(content, "|")

	// First part contains task ID and description
	firstPart := strings.TrimSpace(parts[0])

	// Try to extract task ID
	if matches := taskIDRegex.FindStringSubmatch(firstPart); matches != nil {
		id, err := strconv.Atoi(matches[1])
		if err != nil {
			return nil, fmt.Errorf("invalid task ID: %s", matches[1])
		}
		task.ID = id
		task.Description = strings.TrimSpace(matches[2])
	} else {
		// No explicit ID - this is an error for now (MVP requires explicit IDs)
		return nil, fmt.Errorf("task must have an explicit ID (e.g., '1. Task description')")
	}

	var duration time.Duration
	var hasExplicitStart, hasExplicitEnd bool

	// Parse remaining parts for metadata
	for _, part := range parts[1:] {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Check for date range (highest priority - handles full range in one field)
		if startDate, endDate, ok := p.parseDateRange(part); ok {
			task.StartDate = startDate
			task.EndDate = endDate
			hasExplicitStart = true
			hasExplicitEnd = true
			continue
		}

		// Check for start date field (start:, from:, begin:)
		if matches := startDateFieldRegex.FindStringSubmatch(part); matches != nil {
			if date, ok := p.parseDate(strings.TrimSpace(matches[1])); ok {
				task.StartDate = date
				hasExplicitStart = true
			} else {
				p.addWarning(lineNum, fmt.Sprintf("invalid start date: %s", matches[1]))
			}
			continue
		}

		// Check for end date field (end:, due:, deadline:)
		if matches := endDateFieldRegex.FindStringSubmatch(part); matches != nil {
			if date, ok := p.parseDate(strings.TrimSpace(matches[1])); ok {
				task.EndDate = date
				hasExplicitEnd = true
			} else {
				p.addWarning(lineNum, fmt.Sprintf("invalid end date: %s", matches[1]))
			}
			continue
		}

		// Check for duration field
		if matches := durationFieldRegex.FindStringSubmatch(part); matches != nil {
			if d, ok := p.parseDuration(strings.TrimSpace(matches[1])); ok {
				duration = d
			} else {
				p.addWarning(lineNum, fmt.Sprintf("invalid duration: %s", matches[1]))
			}
			continue
		}

		// Check for assignee field (by:, assignee:, owner:)
		if matches := assigneeFieldRegex.FindStringSubmatch(part); matches != nil {
			assignees := p.parseAssignees(matches[1])
			task.Assignees = append(task.Assignees, assignees...)
			continue
		}

		// Check for @assignee mentions (anywhere in the part)
		if assigneeMatches := assigneeRegex.FindAllStringSubmatch(part, -1); len(assigneeMatches) > 0 {
			for _, match := range assigneeMatches {
				task.Assignees = append(task.Assignees, match[1])
			}
			// Don't continue - there might be other data in this part
		}

		// Check for dependencies (depends:, after:, requires:)
		if matches := dependsRegex.FindStringSubmatch(part); matches != nil {
			depsStr := strings.TrimSpace(matches[1])
			if strings.ToLower(depsStr) != "none" {
				deps, err := p.parseDependencies(depsStr)
				if err != nil {
					p.addWarning(lineNum, fmt.Sprintf("error parsing dependencies: %v", err))
				} else {
					task.Dependencies = deps
				}
			}
			continue
		}
	}

	// If we have start date and duration but no end date, calculate end date
	if hasExplicitStart && !hasExplicitEnd && duration > 0 {
		task.EndDate = task.StartDate.Add(duration).AddDate(0, 0, -1) // -1 because duration is inclusive
		hasExplicitEnd = true
	}

	// If we have end date and duration but no start date, calculate start date
	if !hasExplicitStart && hasExplicitEnd && duration > 0 {
		task.StartDate = task.EndDate.Add(-duration).AddDate(0, 0, 1) // +1 because duration is inclusive
		hasExplicitStart = true
	}

	// Validate required fields
	if task.StartDate.IsZero() || task.EndDate.IsZero() {
		return nil, fmt.Errorf("task %d missing date range", task.ID)
	}

	if task.EndDate.Before(task.StartDate) {
		return nil, fmt.Errorf("task %d: end date cannot be before start date", task.ID)
	}

	// Remove duplicate assignees
	task.Assignees = uniqueStrings(task.Assignees)

	return task, nil
}

// parseDateRange tries to parse a date range from a string.
func (p *Parser) parseDateRange(s string) (start, end time.Time, ok bool) {
	// Try ISO format: YYYY-MM-DD to YYYY-MM-DD
	if matches := dateRangeISORegex.FindStringSubmatch(s); matches != nil {
		start, err1 := time.Parse("2006-01-02", matches[1])
		end, err2 := time.Parse("2006-01-02", matches[2])
		if err1 == nil && err2 == nil {
			return start, end, true
		}
	}

	// Try US format: MM/DD/YYYY to MM/DD/YYYY
	if matches := dateRangeUSRegex.FindStringSubmatch(s); matches != nil {
		start, err1 := time.Parse("1/2/2006", matches[1])
		end, err2 := time.Parse("1/2/2006", matches[2])
		if err1 == nil && err2 == nil {
			return start, end, true
		}
	}

	// Try European format: DD.MM.YYYY to DD.MM.YYYY
	if matches := dateRangeEURegex.FindStringSubmatch(s); matches != nil {
		start, err1 := time.Parse("2.1.2006", matches[1])
		end, err2 := time.Parse("2.1.2006", matches[2])
		if err1 == nil && err2 == nil {
			return start, end, true
		}
	}

	return time.Time{}, time.Time{}, false
}

// parseDate tries to parse a single date from various formats.
func (p *Parser) parseDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)

	// Try relative dates first
	if date, ok := p.parseRelativeDate(s); ok {
		return date, true
	}

	// Try ISO format: YYYY-MM-DD
	if singleDateISORegex.MatchString(s) {
		if date, err := time.Parse("2006-01-02", s); err == nil {
			return date, true
		}
	}

	// Try US format: MM/DD/YYYY
	if singleDateUSRegex.MatchString(s) {
		if date, err := time.Parse("1/2/2006", s); err == nil {
			return date, true
		}
	}

	// Try European format: DD.MM.YYYY
	if singleDateEURegex.MatchString(s) {
		if date, err := time.Parse("2.1.2006", s); err == nil {
			return date, true
		}
	}

	return time.Time{}, false
}

// parseRelativeDate parses relative date expressions like "today", "tomorrow", "+3d".
func (p *Parser) parseRelativeDate(s string) (time.Time, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	today := time.Date(p.Now.Year(), p.Now.Month(), p.Now.Day(), 0, 0, 0, 0, p.Now.Location())

	switch s {
	case "today":
		return today, true
	case "tomorrow":
		return today.AddDate(0, 0, 1), true
	case "yesterday":
		return today.AddDate(0, 0, -1), true
	case "next week":
		return today.AddDate(0, 0, 7), true
	case "next month":
		return today.AddDate(0, 1, 0), true
	}

	// Try +Nd or +Ndays format
	if matches := relativeDaysRegex.FindStringSubmatch(s); matches != nil {
		days, _ := strconv.Atoi(matches[1])
		return today.AddDate(0, 0, days), true
	}

	// Try +Nw or +Nweeks format
	if matches := relativeWeeksRegex.FindStringSubmatch(s); matches != nil {
		weeks, _ := strconv.Atoi(matches[1])
		return today.AddDate(0, 0, weeks*7), true
	}

	return time.Time{}, false
}

// parseDuration parses a duration string like "3d", "2w", "1m".
func (p *Parser) parseDuration(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)

	if matches := durationRegex.FindStringSubmatch(s); matches != nil {
		num, _ := strconv.Atoi(matches[1])
		unit := strings.ToLower(matches[2])

		switch {
		case strings.HasPrefix(unit, "d"):
			return time.Duration(num) * 24 * time.Hour, true
		case strings.HasPrefix(unit, "w"):
			return time.Duration(num) * 7 * 24 * time.Hour, true
		case strings.HasPrefix(unit, "m"):
			return time.Duration(num) * 30 * 24 * time.Hour, true
		}
	}

	return 0, false
}

// parseAssignees parses assignee names from various formats.
func (p *Parser) parseAssignees(s string) []string {
	var assignees []string

	// First, extract any @mentions
	if matches := assigneeRegex.FindAllStringSubmatch(s, -1); len(matches) > 0 {
		for _, match := range matches {
			assignees = append(assignees, match[1])
		}
		return assignees
	}

	// Handle various separator formats: "Bob and Lisa", "Bob, Lisa", "Bob/Lisa", "Bob & Lisa"
	// Replace common separators with a standard one
	normalized := s
	normalized = strings.ReplaceAll(normalized, " and ", ",")
	normalized = strings.ReplaceAll(normalized, " & ", ",")
	normalized = strings.ReplaceAll(normalized, "/", ",")
	normalized = strings.ReplaceAll(normalized, ";", ",")

	// Split by comma
	parts := strings.Split(normalized, ",")
	for _, part := range parts {
		name := strings.TrimSpace(part)
		// Remove @ prefix if present
		name = strings.TrimPrefix(name, "@")
		if name != "" {
			assignees = append(assignees, name)
		}
	}

	return assignees
}

// parseDependencies parses a comma-separated list of task IDs.
func (p *Parser) parseDependencies(s string) ([]int, error) {
	deps := make([]int, 0)

	// Handle "none" case
	if strings.ToLower(strings.TrimSpace(s)) == "none" {
		return deps, nil
	}

	// Split by comma, space, "and", or "&"
	normalized := s
	normalized = strings.ReplaceAll(normalized, " and ", ",")
	normalized = strings.ReplaceAll(normalized, " & ", ",")
	parts := regexp.MustCompile(`[,\s]+`).Split(normalized, -1)

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Handle range syntax: "1-3" means tasks 1, 2, 3
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) == 2 {
				start, err1 := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
				end, err2 := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
				if err1 == nil && err2 == nil && start <= end {
					for i := start; i <= end; i++ {
						deps = append(deps, i)
					}
					continue
				}
			}
		}

		id, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("invalid dependency ID: %s", part)
		}
		deps = append(deps, id)
	}

	return uniqueInts(deps), nil
}

// addWarning adds a warning message.
func (p *Parser) addWarning(lineNum int, message string) {
	p.Warnings = append(p.Warnings, fmt.Sprintf("line %d: %s", lineNum, message))
}

// HasWarnings returns true if there are any warnings.
func (p *Parser) HasWarnings() bool {
	return len(p.Warnings) > 0
}

// uniqueStrings removes duplicates from a string slice.
func uniqueStrings(slice []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(slice))
	for _, s := range slice {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

// uniqueInts removes duplicates from an int slice.
func uniqueInts(slice []int) []int {
	seen := make(map[int]bool)
	result := make([]int, 0, len(slice))
	for _, i := range slice {
		if !seen[i] {
			seen[i] = true
			result = append(result, i)
		}
	}
	return result
}
