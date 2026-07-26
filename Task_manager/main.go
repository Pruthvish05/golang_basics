package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

const taskFile = "tasks.json"

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	DueDate   time.Time `json:"due_date"`
}

func savetasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshalling tasks: %v", err)
	}
	err = os.WriteFile(taskFile, data, 0644)
	if err != nil {
		return fmt.Errorf("error writing tasks to file: %v", err)
	}
	return nil
}

func loadtasks() ([]Task, error) {
	if _, err := os.Stat(taskFile); os.IsNotExist(err) {
		return []Task{}, nil
	}
	data, err := os.ReadFile(taskFile)
	if err != nil {
		return nil, fmt.Errorf("error reading tasks from file: %v", err)
	}
	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, fmt.Errorf("error unmarshalling tasks: %v", err)
	}
	return tasks, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: task_manager <command> [arguments]")
		fmt.Println("Commands:")
		fmt.Println("  add <title> <due_date (YYYY-MM-DD)> - Add a new task")
		fmt.Println("  list - List all tasks")
		return
	}

	tasks, err := loadtasks()
	if err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		// Expects at least: app_name add <title> <due_date>
		if len(os.Args) < 4 {
			fmt.Println("Usage: task_manager add <title> <due_date (YYYY-MM-DD)>")
			return
		}

		// Last argument is expected to be the date
		dateStr := os.Args[len(os.Args)-1]
		// Everything between "add" and the date becomes the title
		title := strings.Join(os.Args[2:len(os.Args)-1], " ")

		// Parse the date (Format: YYYY-MM-DD)
		dueDate, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			fmt.Printf("Error parsing due date (use YYYY-MM-DD): %v\n", err)
			return
		}

		newTask := Task{
			ID:        len(tasks) + 1,
			Title:     title,
			Completed: false,
			DueDate:   dueDate,
		}

		tasks = append(tasks, newTask)
		err = savetasks(tasks)
		if err != nil {
			fmt.Printf("Error saving tasks: %v\n", err)
			return
		}
		fmt.Println("Task added successfully")

	case "list":
		if len(tasks) == 0 {
			fmt.Println("No tasks found")
			return
		}
		fmt.Println("Tasks:")
		for _, task := range tasks {
			status := "Pending"
			if task.Completed {
				status = "Completed"
			}
			fmt.Printf("ID: %d, Title: %s, Status: %s, Due Date: %s\n", task.ID, task.Title, status, task.DueDate.Format("2006-01-02"))
		}
		fmt.Println()

	default:
		fmt.Println("Unknown command")
	}
}
