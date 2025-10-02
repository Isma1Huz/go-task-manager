package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Task represents a single task with an ID, description, and completion status
type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// TaskManager handles all task operations and file persistence
type TaskManager struct {
	Tasks    []Task
	filename string
}

// NewTaskManager creates a new task manager and loads existing tasks from file
func NewTaskManager(filename string) *TaskManager {
	tm := &TaskManager{
		Tasks:    []Task{},
		filename: filename,
	}
	tm.loadTasks()
	return tm
}

// loadTasks reads tasks from the JSON file
func (tm *TaskManager) loadTasks() {
	data, err := os.ReadFile(tm.filename)
	if err != nil {
		// File doesn't exist yet - that's okay, we'll create it later
		return
	}

	json.Unmarshal(data, &tm.Tasks)
}

// saveTasks writes all tasks to the JSON file
func (tm *TaskManager) saveTasks() error {
	data, err := json.MarshalIndent(tm.Tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tm.filename, data, 0644)
}

// AddTask creates a new task and saves it
func (tm *TaskManager) AddTask(description string) {
	// Generate new ID (one more than the highest existing ID)
	newID := 1
	for _, task := range tm.Tasks {
		if task.ID >= newID {
			newID = task.ID + 1
		}
	}

	newTask := Task{
		ID:          newID,
		Description: description,
		Completed:   false,
	}

	tm.Tasks = append(tm.Tasks, newTask)
	tm.saveTasks()
	fmt.Printf("✓ Task added: %s (ID: %d)\n", description, newID)
}

// ListTasks displays all tasks with their status
func (tm *TaskManager) ListTasks() {
	if len(tm.Tasks) == 0 {
		fmt.Println("No tasks yet! Add one with: go run main.go add \"Task description\"")
		return
	}

	fmt.Println("\n📋 Your Tasks:")
	fmt.Println("─────────────────────────────────")
	for _, task := range tm.Tasks {
		status := "PENDING"
		icon := "⭕"
		if task.Completed {
			status = "DONE"
			icon = "✓"
		}
		fmt.Printf("%s %d. [%s] %s\n", icon, task.ID, status, task.Description)
	}
	fmt.Println("─────────────────────────────────\n")
}

// CompleteTask marks a task as completed
func (tm *TaskManager) CompleteTask(id int) {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			tm.Tasks[i].Completed = true
			tm.saveTasks()
			fmt.Printf("✓ Task %d marked as complete!\n", id)
			return
		}
	}
	fmt.Printf("❌ Task with ID %d not found\n", id)
}

// DeleteTask removes a task by ID
func (tm *TaskManager) DeleteTask(id int) {
	for i, task := range tm.Tasks {
		if task.ID == id {
			// Remove task by creating a new slice without it
			tm.Tasks = append(tm.Tasks[:i], tm.Tasks[i+1:]...)
			tm.saveTasks()
			fmt.Printf("✓ Task %d deleted\n", id)
			return
		}
	}
	fmt.Printf("❌ Task with ID %d not found\n", id)
}

func main() {
	tm := NewTaskManager("tasks.json")

	if len(os.Args) < 2 {
		fmt.Println("Go Task Manager")
		fmt.Println("\nUsage:")
		fmt.Println("  go run main.go add \"Task description\"    - Add a new task")
		fmt.Println("  go run main.go list                       - List all tasks")
		fmt.Println("  go run main.go complete <id>              - Mark task as complete")
		fmt.Println("  go run main.go delete <id>                - Delete a task")
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("❌ Please provide a task description")
			return
		}
		tm.AddTask(os.Args[2])

	case "list":
		tm.ListTasks()

	case "complete":
		if len(os.Args) < 3 {
			fmt.Println("❌ Please provide a task ID")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("❌ Invalid task ID")
			return
		}
		tm.CompleteTask(id)

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("❌ Please provide a task ID")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("❌ Invalid task ID")
			return
		}
		tm.DeleteTask(id)

	default:
		fmt.Printf("❌ Unknown command: %s\n", command)
	}
}
