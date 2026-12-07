// Package task holds the Task type and the rules for changing a List.
package task

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type List struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

var (
	ErrNotFound      = errors.New("task not found")
	ErrEmptyTitle    = errors.New("title cannot be empty")
	ErrInvalidFilter = errors.New("invalid filter")
)

// Add appends a task with the next ID; blank titles are rejected.
func (l *List) Add(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTitle
	}
	l.NextID++
	t := Task{ID: l.NextID, Title: title, CreatedAt: time.Now()}
	l.Tasks = append(l.Tasks, t)
	return t, nil
}

// Complete marks the task done. Index into the slice: writing to the loop
// variable of "for _, t := range" would only change a copy.
func (l *List) Complete(id int) error {
	for i := range l.Tasks {
		if l.Tasks[i].ID == id {
			l.Tasks[i].Done = true
			return nil
		}
	}
	return fmt.Errorf("complete %d: %w", id, ErrNotFound)
}

// Delete removes the task with the given ID.
func (l *List) Delete(id int) error {
	for i := range l.Tasks {
		if l.Tasks[i].ID == id {
			l.Tasks = append(l.Tasks[:i], l.Tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("delete %d: %w", id, ErrNotFound)
}

// Filter returns the tasks matching "all", "pending" or "done".
func (l *List) Filter(filter string) ([]Task, error) {
	var out []Task
	switch filter {
	case "all", "":
		return append(out, l.Tasks...), nil
	case "pending", "done":
		wantDone := filter == "done"
		for _, t := range l.Tasks {
			if t.Done == wantDone {
				out = append(out, t)
			}
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%w %q (use all, pending or done)", ErrInvalidFilter, filter)
	}
}
