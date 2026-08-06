package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s := New(filepath.Join(t.TempDir(), "tasks.json"))
	if err := s.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	return s
}

func mustAdd(t *testing.T, s *Store, title, priority string, deadline int64) Task {
	t.Helper()
	task, err := s.Add(title, priority, deadline)
	if err != nil {
		t.Fatalf("Add(%q, %q, %d) failed: %v", title, priority, deadline, err)
	}
	return task
}

func TestAddAssignsSequentialIDsAndDefaults(t *testing.T) {
	s := newTestStore(t)

	first := mustAdd(t, s, "Buy milk", "high", 1000)
	second := mustAdd(t, s, "  Walk the dog  ", "", 2000)

	if first.ID != 1 || second.ID != 2 {
		t.Errorf("got IDs %d and %d, want 1 and 2", first.ID, second.ID)
	}
	if first.Status != StatusTodo {
		t.Errorf("got status %q, want %q", first.Status, StatusTodo)
	}
	if second.Title != "Walk the dog" {
		t.Errorf("got title %q, want it trimmed", second.Title)
	}
}

func TestAddRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		priority string
	}{
		{"empty title", "", "low"},
		{"blank title", "   ", "low"},
		{"unknown priority", "Task", "urgent"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			if _, err := s.Add(tt.title, tt.priority, 0); err == nil {
				t.Errorf("Add(%q, %q) succeeded, want error", tt.title, tt.priority)
			}
			if got := len(s.Tasks()); got != 0 {
				t.Errorf("invalid task was stored, got %d tasks", got)
			}
		})
	}
}

func TestToggle(t *testing.T) {
	s := newTestStore(t)
	task := mustAdd(t, s, "Buy milk", "low", 0)

	toggled, err := s.Toggle(task.ID)
	if err != nil {
		t.Fatalf("Toggle failed: %v", err)
	}
	if toggled.Status != StatusDone {
		t.Errorf("got status %q, want %q", toggled.Status, StatusDone)
	}

	toggled, err = s.Toggle(task.ID)
	if err != nil {
		t.Fatalf("second Toggle failed: %v", err)
	}
	if toggled.Status != StatusTodo {
		t.Errorf("got status %q, want %q", toggled.Status, StatusTodo)
	}

	if _, err := s.Toggle(99); !errors.Is(err, ErrNotFound) {
		t.Errorf("got error %v, want ErrNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	s := newTestStore(t)
	a := mustAdd(t, s, "A", "", 0)
	b := mustAdd(t, s, "B", "", 0)

	if err := s.Delete(a.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	tasks := s.Tasks()
	if len(tasks) != 1 || tasks[0].ID != b.ID {
		t.Errorf("got tasks %+v, want only ID %d", tasks, b.ID)
	}

	if err := s.Delete(a.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("got error %v, want ErrNotFound", err)
	}
}

func TestChangesPersistAcrossLoads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")

	s := New(path)
	if err := s.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	mustAdd(t, s, "Buy milk", "high", 1000)
	done := mustAdd(t, s, "Walk the dog", "low", 2000)
	if _, err := s.Toggle(done.ID); err != nil {
		t.Fatalf("Toggle failed: %v", err)
	}

	reloaded := New(path)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("reload failed: %v", err)
	}

	tasks := reloaded.Tasks()
	if len(tasks) != 2 {
		t.Fatalf("got %d tasks after reload, want 2", len(tasks))
	}
	if tasks[0].Title != "Buy milk" || tasks[0].Status != StatusTodo {
		t.Errorf("first task corrupted after reload: %+v", tasks[0])
	}
	if tasks[1].Status != StatusDone {
		t.Errorf("got status %q after reload, want %q", tasks[1].Status, StatusDone)
	}

	next := mustAdd(t, reloaded, "New after reload", "", 0)
	if next.ID != 3 {
		t.Errorf("got ID %d after reload, want 3", next.ID)
	}
}

func TestLoadMissingAndEmptyFile(t *testing.T) {
	s := newTestStore(t) // missing file
	if got := len(s.Tasks()); got != 0 {
		t.Errorf("got %d tasks from missing file, want 0", got)
	}

	// Older versions wrote a zero-byte file on first run.
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	empty := New(path)
	if err := empty.Load(); err != nil {
		t.Fatalf("Load of empty file failed: %v", err)
	}
	if got := len(empty.Tasks()); got != 0 {
		t.Errorf("got %d tasks from empty file, want 0", got)
	}
}

func TestLoadCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := New(path).Load(); err == nil {
		t.Error("Load of corrupt file succeeded, want error")
	}
}

func TestTasksReturnsACopy(t *testing.T) {
	s := newTestStore(t)
	mustAdd(t, s, "Buy milk", "", 0)

	tasks := s.Tasks()
	tasks[0].Title = "mutated"

	if got := s.Tasks()[0].Title; got != "Buy milk" {
		t.Errorf("caller mutation leaked into the store: got %q", got)
	}
}
