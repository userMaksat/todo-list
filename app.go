package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type Task struct {
	Id       int    `json:"id"`
	Title    string `json:"title"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
	Deadline int    `json:"deadline"`
}
type TaskManager struct {
	Tasks []Task `json:"tasks"`
}

var Manager *TaskManager = &TaskManager{make([]Task, 0)}

const filename = "data.json"

func getData() {
	Manager = &TaskManager{make([]Task, 0)}

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		err := ioutil.WriteFile(filename, []byte(""), 0644)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return
	}

	file, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	err = json.Unmarshal(file, Manager)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func saveData() {
	data, err := json.MarshalIndent(Manager, "", "  ")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	os.WriteFile(filename, data, 0644)
}

func (a *App) GetTasks() []Task {
	getData()
	return Manager.Tasks
}

func (a *App) AddTask(id int, title string, priority string, deadline int) {
	getData()

	newTask := Task{id, title, priority, "todo", deadline}
	Manager.Tasks = append(Manager.Tasks, newTask)

	saveData()
}

func (a *App) DeleteTask(id int) {
	getData()

	pos := -1
	for i, task := range Manager.Tasks {
		if task.Id == id {
			pos = i
			break
		}
	}
	if pos != -1 {
		Manager.Tasks = append(Manager.Tasks[:pos], Manager.Tasks[pos+1:]...)
	}

	saveData()
}

func (a *App) ToggleTask(id int) {
	getData()

	pos := -1
	for i, task := range Manager.Tasks {
		if task.Id == id {
			pos = i
			break
		}
	}
	if pos != -1 {
		if Manager.Tasks[pos].Status == "done" {
			Manager.Tasks[pos].Status = "todo"
		} else {
			Manager.Tasks[pos].Status = "done"
		}
	}

	saveData()
}
