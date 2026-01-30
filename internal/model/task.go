// Package model defines the core data structures for Ganttdown.
package model

import "time"

// TaskStatus represents the current status of a task.
type TaskStatus int

const (
	StatusPending TaskStatus = iota
	StatusInProgress
	StatusCompleted
	StatusOverdue
)

// Task represents a single task item parsed from the markdown input.
type Task struct {
	ID           int       // Unique task identifier (from the task number)
	Description  string    // Task description text
	Assignees    []string  // List of assignees (without @ prefix)
	StartDate    time.Time // Task start date
	EndDate      time.Time // Task end date
	Dependencies []int     // List of task IDs this task depends on
	Completed    bool      // Whether the task is marked as completed [x]
}

// Duration returns the duration of the task in days.
func (t *Task) Duration() int {
	return int(t.EndDate.Sub(t.StartDate).Hours()/24) + 1
}

// Status returns the current status of the task based on the given reference time.
func (t *Task) Status(now time.Time) TaskStatus {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if t.Completed {
		return StatusCompleted
	}

	// Task hasn't started yet
	if today.Before(t.StartDate) {
		return StatusPending
	}

	// Task is overdue (past end date and not completed)
	if today.After(t.EndDate) {
		return StatusOverdue
	}

	// Task is in progress (between start and end date)
	return StatusInProgress
}

// Section represents a group of tasks under a heading.
type Section struct {
	Name  string // Section heading text (from ## Heading)
	Tasks []Task // Tasks in this section
}

// Project represents the entire parsed markdown document.
type Project struct {
	Title    string    // Project title (from # Heading)
	Sections []Section // Sections containing tasks
}

// AllTasks returns a flat list of all tasks across all sections.
func (p *Project) AllTasks() []Task {
	var tasks []Task
	for _, section := range p.Sections {
		tasks = append(tasks, section.Tasks...)
	}
	return tasks
}

// TaskByID returns a task by its ID, or nil if not found.
func (p *Project) TaskByID(id int) *Task {
	for i := range p.Sections {
		for j := range p.Sections[i].Tasks {
			if p.Sections[i].Tasks[j].ID == id {
				return &p.Sections[i].Tasks[j]
			}
		}
	}
	return nil
}

// DateRange returns the earliest start date and latest end date across all tasks.
func (p *Project) DateRange() (start, end time.Time) {
	tasks := p.AllTasks()
	if len(tasks) == 0 {
		return time.Time{}, time.Time{}
	}

	start = tasks[0].StartDate
	end = tasks[0].EndDate

	for _, task := range tasks[1:] {
		if task.StartDate.Before(start) {
			start = task.StartDate
		}
		if task.EndDate.After(end) {
			end = task.EndDate
		}
	}

	return start, end
}

// TotalTasks returns the total number of tasks in the project.
func (p *Project) TotalTasks() int {
	count := 0
	for _, section := range p.Sections {
		count += len(section.Tasks)
	}
	return count
}

// CompletedTasks returns the number of completed tasks in the project.
func (p *Project) CompletedTasks() int {
	count := 0
	for _, section := range p.Sections {
		for _, task := range section.Tasks {
			if task.Completed {
				count++
			}
		}
	}
	return count
}
