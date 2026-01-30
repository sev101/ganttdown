// Package scheduler handles dependency validation and scheduling logic.
package scheduler

import (
	"fmt"

	"github.com/ganttdown/ganttdown/internal/model"
)

// ValidationError represents a validation issue found in the project.
type ValidationError struct {
	TaskID  int
	Message string
}

func (e ValidationError) Error() string {
	if e.TaskID > 0 {
		return fmt.Sprintf("task %d: %s", e.TaskID, e.Message)
	}
	return e.Message
}

// ValidationResult contains the results of project validation.
type ValidationResult struct {
	Errors   []ValidationError
	Warnings []string
}

// IsValid returns true if there are no errors.
func (r *ValidationResult) IsValid() bool {
	return len(r.Errors) == 0
}

// Scheduler validates and analyzes project schedules.
type Scheduler struct {
	project *model.Project
	taskMap map[int]*model.Task
}

// New creates a new Scheduler for the given project.
func New(project *model.Project) *Scheduler {
	s := &Scheduler{
		project: project,
		taskMap: make(map[int]*model.Task),
	}

	// Build task lookup map
	for i := range project.Sections {
		for j := range project.Sections[i].Tasks {
			task := &project.Sections[i].Tasks[j]
			s.taskMap[task.ID] = task
		}
	}

	return s
}

// Validate checks the project for errors and warnings.
func (s *Scheduler) Validate() *ValidationResult {
	result := &ValidationResult{
		Errors:   make([]ValidationError, 0),
		Warnings: make([]string, 0),
	}

	// Check for duplicate task IDs
	s.checkDuplicateIDs(result)

	// Check for missing dependencies
	s.checkMissingDependencies(result)

	// Check for circular dependencies
	s.checkCircularDependencies(result)

	// Check dependency timing
	s.checkDependencyTiming(result)

	return result
}

// checkDuplicateIDs checks for duplicate task IDs.
func (s *Scheduler) checkDuplicateIDs(result *ValidationResult) {
	seen := make(map[int]bool)

	for _, section := range s.project.Sections {
		for _, task := range section.Tasks {
			if seen[task.ID] {
				result.Errors = append(result.Errors, ValidationError{
					TaskID:  task.ID,
					Message: "duplicate task ID",
				})
			}
			seen[task.ID] = true
		}
	}
}

// checkMissingDependencies checks if all referenced dependencies exist.
func (s *Scheduler) checkMissingDependencies(result *ValidationResult) {
	for _, section := range s.project.Sections {
		for _, task := range section.Tasks {
			for _, depID := range task.Dependencies {
				if _, exists := s.taskMap[depID]; !exists {
					result.Errors = append(result.Errors, ValidationError{
						TaskID:  task.ID,
						Message: fmt.Sprintf("depends on non-existent task %d", depID),
					})
				}
			}
		}
	}
}

// checkCircularDependencies detects circular dependencies using DFS.
func (s *Scheduler) checkCircularDependencies(result *ValidationResult) {
	// States for cycle detection
	const (
		unvisited = iota
		visiting
		visited
	)

	state := make(map[int]int)
	for id := range s.taskMap {
		state[id] = unvisited
	}

	var hasCycle bool
	var cycleStart int

	var visit func(id int) bool
	visit = func(id int) bool {
		if state[id] == visited {
			return false
		}
		if state[id] == visiting {
			cycleStart = id
			return true
		}

		state[id] = visiting

		task := s.taskMap[id]
		if task != nil {
			for _, depID := range task.Dependencies {
				if visit(depID) {
					return true
				}
			}
		}

		state[id] = visited
		return false
	}

	for id := range s.taskMap {
		if state[id] == unvisited {
			if visit(id) {
				hasCycle = true
				break
			}
		}
	}

	if hasCycle {
		result.Errors = append(result.Errors, ValidationError{
			TaskID:  cycleStart,
			Message: "circular dependency detected",
		})
	}
}

// checkDependencyTiming validates that dependent tasks start after their dependencies end.
func (s *Scheduler) checkDependencyTiming(result *ValidationResult) {
	for _, section := range s.project.Sections {
		for _, task := range section.Tasks {
			for _, depID := range task.Dependencies {
				dep := s.taskMap[depID]
				if dep == nil {
					continue // Already reported as missing dependency
				}

				// Check if task starts before dependency ends
				if task.StartDate.Before(dep.EndDate) {
					result.Warnings = append(result.Warnings,
						fmt.Sprintf("task %d starts before dependency %d ends (%s < %s)",
							task.ID, depID,
							task.StartDate.Format("2006-01-02"),
							dep.EndDate.Format("2006-01-02")))
				}
			}
		}
	}
}

// GetDependencyOrder returns tasks in dependency order (topological sort).
// Tasks with no dependencies come first.
func (s *Scheduler) GetDependencyOrder() []int {
	// Kahn's algorithm for topological sort
	inDegree := make(map[int]int)
	for id := range s.taskMap {
		inDegree[id] = 0
	}

	// Calculate in-degrees
	for _, task := range s.taskMap {
		for _, depID := range task.Dependencies {
			inDegree[task.ID]++
			_ = depID // depID is the dependency, task.ID depends on it
		}
	}

	// Start with tasks that have no dependencies
	queue := make([]int, 0)
	for id, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, id)
		}
	}

	result := make([]int, 0, len(s.taskMap))
	for len(queue) > 0 {
		// Pop from queue
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Reduce in-degree for dependent tasks
		for _, task := range s.taskMap {
			for _, depID := range task.Dependencies {
				if depID == current {
					inDegree[task.ID]--
					if inDegree[task.ID] == 0 {
						queue = append(queue, task.ID)
					}
				}
			}
		}
	}

	return result
}
