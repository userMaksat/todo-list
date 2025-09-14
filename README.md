## 📝 Todo List App (Wails + React)

A simple yet powerful Todo List application built with Wails

---

## 🚀 Features
1. User Interface
- Input field for entering task title
- Button for adding tasks
- Task list display with clean CSS styling
- Visual differentiation between done and to-do tasks

2. Adding a Task
- Input validation (prevents empty tasks)
- Set a deadline for each task
- Assign a priority level (e.g., Low, Medium, High)

3. Deleting a Task
- Delete function available for each task
- Confirmation modal before deleting

4. Managing Tasks
- Mark tasks as done
- Done tasks get strikethrough style
- Done tasks are moved into a separate section
- Cancel "done" state (restore back to todo list)

5. Saving State
- Tasks are persisted automatically when closing the app
- Tasks are restored when reopening the app

6. Filtering & Sorting
- Filter tasks by:
- Status (All / To-Do / Done)
- Date
- Sort tasks by:
- - Added date
- Priority

---

## 🎥 Demo Video

[▶ Watch the demo](assets/demo.webm)

---

## 🛠️ Build & Run

#### Prerequisites

- Go
- node.js & npm
- Wails CLI

#### Clone & Install
```
git clone https://github.com/your-username/todo-wails-react.git
cd todo-wails-react
```

#### Build & Run on Ubuntu 24.04
```
wails build -tags webkit2_41
./build/bin/todo-list
```