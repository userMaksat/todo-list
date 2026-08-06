package main

import (
	"todo-list/internal/store"
)

// App exposes task operations to the frontend. All state lives in the
// store; App is only the Wails binding layer.
type App struct {
	store *store.Store
}

// NewApp creates a new App backed by the given store.
func NewApp(s *store.Store) *App {
	return &App{store: s}
}

// GetTasks returns all tasks in insertion order.
func (a *App) GetTasks() []store.Task {
	return a.store.Tasks()
}

// AddTask validates and stores a new task, returning the stored entry.
// The ID is assigned by the backend.
func (a *App) AddTask(title string, priority string, deadline int64) (store.Task, error) {
	return a.store.Add(title, priority, deadline)
}

// DeleteTask removes the task with the given ID.
func (a *App) DeleteTask(id int) error {
	return a.store.Delete(id)
}

// ToggleTask flips a task between todo and done, returning the updated
// entry.
func (a *App) ToggleTask(id int) (store.Task, error) {
	return a.store.Toggle(id)
}
