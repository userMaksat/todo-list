// Package store keeps the task list in memory and persists every change
// to a JSON file on disk.
package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Task statuses.
const (
	StatusTodo = "todo"
	StatusDone = "done"
)

// ErrNotFound is returned when no task matches the requested ID.
var ErrNotFound = errors.New("task not found")

// Task is a single to-do item. Deadline is a Unix timestamp in
// milliseconds, matching JavaScript's Date.getTime().
type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
	Deadline int64  `json:"deadline"`
}

// dataFile is the on-disk representation of the task list.
type dataFile struct {
	Tasks []Task `json:"tasks"`
}

// Store is safe for concurrent use; the Wails runtime may call the bound
// methods from multiple goroutines.
type Store struct {
	mu     sync.Mutex
	path   string
	tasks  []Task
	nextID int
}

// New returns a Store backed by the file at path. Call Load before use.
func New(path string) *Store {
	return &Store{path: path}
}

// Load reads the task list from disk. A missing or empty file is not an
// error: it simply yields no tasks.
func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read data file: %w", err)
	}

	var f dataFile
	if len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, &f); err != nil {
			return fmt.Errorf("parse %s: %w", s.path, err)
		}
	}

	s.tasks = f.Tasks
	s.nextID = 1
	for _, t := range s.tasks {
		if t.ID >= s.nextID {
			s.nextID = t.ID + 1
		}
	}
	return nil
}

// Tasks returns a copy of all tasks in insertion order.
func (s *Store) Tasks() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.tasks)
}

// Add validates and stores a new task, returning the stored entry.
func (s *Store) Add(title, priority string, deadline int64) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, errors.New("title must not be empty")
	}
	if !validPriority(priority) {
		return Task{}, fmt.Errorf("invalid priority %q", priority)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	task := Task{
		ID:       s.nextID,
		Title:    title,
		Priority: priority,
		Status:   StatusTodo,
		Deadline: deadline,
	}
	updated := append(slices.Clone(s.tasks), task)
	if err := s.save(updated); err != nil {
		return Task{}, err
	}
	s.tasks = updated
	s.nextID++
	return task, nil
}

// Toggle flips a task between todo and done, returning the updated entry.
func (s *Store) Toggle(id int) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID != id {
			continue
		}
		if t.Status == StatusDone {
			t.Status = StatusTodo
		} else {
			t.Status = StatusDone
		}
		updated := slices.Clone(s.tasks)
		updated[i] = t
		if err := s.save(updated); err != nil {
			return Task{}, err
		}
		s.tasks = updated
		return t, nil
	}
	return Task{}, fmt.Errorf("%w: id %d", ErrNotFound, id)
}

// Delete removes the task with the given ID.
func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tasks {
		if t.ID != id {
			continue
		}
		updated := slices.Delete(slices.Clone(s.tasks), i, i+1)
		if err := s.save(updated); err != nil {
			return err
		}
		s.tasks = updated
		return nil
	}
	return fmt.Errorf("%w: id %d", ErrNotFound, id)
}

// save writes the given task list to disk atomically: the data goes to a
// temporary file first and is then moved into place, so a crash mid-write
// cannot corrupt the existing file. The in-memory state is only updated
// by the caller after a successful save, keeping memory and disk in sync.
func (s *Store) save(tasks []Task) error {
	data, err := json.MarshalIndent(dataFile{Tasks: tasks}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode tasks: %w", err)
	}

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(s.path)+".tmp-")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return fmt.Errorf("replace data file: %w", err)
	}
	return nil
}

func validPriority(p string) bool {
	switch p {
	case "", "low", "medium", "high":
		return true
	}
	return false
}
