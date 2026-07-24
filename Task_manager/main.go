package main

import (
	"encoding/json"
	"fmt"
	"os"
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
	tasks, err := loadtasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}
	fmt.Println("Loaded tasks:", len(tasks))
	for _, task := range tasks {
		fmt.Printf("ID: %d, Title: %s, Completed: %t, Due Date: %s\n", task.ID, task.Title, task.Completed, task.DueDate.Format("2006-01-02"))
	}
	newtask := Task{
		ID:        len(tasks) + 1,
		Title:     "New Task",
		Completed: false,
		DueDate:   time.Now().Add(48 * time.Hour),
	}
	tasks = append(tasks, newtask)
	err = savetasks(tasks)
	if err != nil {
		fmt.Println("Error saving tasks:", err)
		return
	}
	fmt.Println("New task added successfully")
}
