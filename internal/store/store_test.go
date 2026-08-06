package store

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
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

func TestFilteredByStatus(t *testing.T) {
	s := newTestStore(t)
	mustAdd(t, s, "Active", "", 0)
	done := mustAdd(t, s, "Done", "", 0)
	if _, err := s.Toggle(done.ID); err != nil {
		t.Fatalf("Toggle failed: %v", err)
	}

	got, err := s.Filtered(Query{Status: StatusDone})
	if err != nil {
		t.Fatalf("Filtered failed: %v", err)
	}
	if len(got) != 1 || got[0].Title != "Done" {
		t.Errorf("got %+v, want only the done task", got)
	}
}

func TestFilterTasksByDeadline(t *testing.T) {
	// Wednesday, 15:00 local time. The week runs Monday Aug 3 through
	// Sunday Aug 9.
	now := time.Date(2026, time.August, 5, 15, 0, 0, 0, time.Local)
	deadline := func(day, hour int) int64 {
		return time.Date(2026, time.August, day, hour, 0, 0, 0, time.Local).UnixMilli()
	}
	tasks := []Task{
		{ID: 1, Title: "overdue", Deadline: deadline(4, 12)},
		{ID: 2, Title: "today", Deadline: deadline(5, 18)},
		{ID: 3, Title: "this week", Deadline: deadline(7, 12)},
		{ID: 4, Title: "next week", Deadline: deadline(12, 12)},
	}

	tests := []struct {
		due  string
		want []string
	}{
		{"", []string{"overdue", "today", "this week", "next week"}},
		{DueToday, []string{"today"}},
		{DueThisWeek, []string{"today", "this week"}},
		{DueOverdue, []string{"overdue"}},
	}
	for _, tt := range tests {
		t.Run("due="+tt.due, func(t *testing.T) {
			var got []string
			for _, task := range filterTasks(tasks, Query{Due: tt.due}, now) {
				got = append(got, task.Title)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilteredSortsByPriority(t *testing.T) {
	s := newTestStore(t)
	mustAdd(t, s, "none", "", 0)
	mustAdd(t, s, "high", "high", 0)
	mustAdd(t, s, "low", "low", 0)
	mustAdd(t, s, "medium", "medium", 0)

	got, err := s.Filtered(Query{Sort: SortPriority})
	if err != nil {
		t.Fatalf("Filtered failed: %v", err)
	}

	var titles []string
	for _, task := range got {
		titles = append(titles, task.Title)
	}
	want := []string{"none", "low", "medium", "high"}
	if !slices.Equal(titles, want) {
		t.Errorf("got order %v, want %v", titles, want)
	}
}

func TestFilteredRejectsInvalidQuery(t *testing.T) {
	s := newTestStore(t)

	for _, q := range []Query{
		{Status: "bogus"},
		{Due: "tomorrow"},
		{Sort: "title"},
	} {
		if _, err := s.Filtered(q); err == nil {
			t.Errorf("Filtered(%+v) succeeded, want error", q)
		}
	}
}

func TestFilteredNeverReturnsNil(t *testing.T) {
	// A nil slice would reach the frontend as JSON null instead of [].
	s := newTestStore(t)

	got, err := s.Filtered(Query{})
	if err != nil {
		t.Fatalf("Filtered failed: %v", err)
	}
	if got == nil {
		t.Error("Filtered returned nil for an empty store, want empty slice")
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
