// Package task holds the task domain model, its validation rules and the
// Store interface that persistence implementations satisfy.
package task

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxTitleLength is the longest title a task can have, in characters.
const MaxTitleLength = 200

var (
	// ErrNotFound is returned by a Store when a task does not exist.
	ErrNotFound = errors.New("task not found")
	// ErrInvalidTitle is returned when a title is empty or too long.
	ErrInvalidTitle = errors.New("title must be between 1 and 200 characters")
)

// Task is a single to-do item.
type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"createdAt"`
}

// Patch describes a partial update. Nil fields are left unchanged.
type Patch struct {
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

// Store persists tasks. Implementations must return ErrNotFound for
// unknown IDs and must not validate input: callers do that.
type Store interface {
	List(ctx context.Context) ([]Task, error)
	Create(ctx context.Context, title string) (Task, error)
	Update(ctx context.Context, id int64, patch Patch) (Task, error)
	Delete(ctx context.Context, id int64) error
}

// NormalizeTitle trims a title and checks its length.
func NormalizeTitle(title string) (string, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > MaxTitleLength {
		return "", ErrInvalidTitle
	}
	return trimmed, nil
}
