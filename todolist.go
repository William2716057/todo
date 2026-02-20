package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const dataFile = "tasks.json"

// Task represents a single to-do item
type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func loadTasks() ([]Task, error) {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(file, &tasks)
	return tasks, err
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func addTask(title string) {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	id := 1
	if len(tasks) > 0 {
		id = tasks[len(tasks)-1].ID + 1
	}

	task := Task{ID: id, Title: title, Completed: false}
	tasks = append(tasks, task)

	saveTasks(tasks)
	fmt.Println("Added task:", title)
}

func listTasks() {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Could not load tasks:", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	for _, task := range tasks {
		status := " "
		if task.Completed {
			status = "Done"
		}
		fmt.Printf("[%s] %d: %s\n", status, task.ID, task.Title)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run todolist.go add \"task description\"")
		fmt.Println("  go run todolist.go list")
		fmt.Println("  go run todolist.go done <id>")
		return
	}

	command := os.Args[1]

	switch command {

	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task description.")
			return
		}
		addTask(os.Args[2])

	case "list":
		listTasks()

	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task ID.")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid ID.")
			return
		}
		fmt.Println("Done command not implemented yet, ID:", id)

	default:
		fmt.Println("Unknown command.")
	}
}
