package task

import (
	"fmt"
	"os"
	"time"
)

type Status = string

const (
	STATUS_TODO        = "todo"
	STATUS_DONE        = "done"
	STATUS_IN_PROGRESS = "in-progress"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func ValidateStatus(status Status) error {
	if status != STATUS_DONE && status != STATUS_TODO && status != STATUS_IN_PROGRESS {
		return fmt.Errorf("Status: %s, is not valid", status)
	}
	return nil
}

func GetLastID(tasks []*Task) int {
	if len(tasks) == 0 {
		return 0
	}
	return tasks[len(tasks)-1].ID
}

func NewTask(id int, description string) *Task {
	return &Task{
		ID:          id,
		Description: description,
		Status:      STATUS_TODO,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func ListTasks(tasks []*Task, status Status) {
	higher := 0
	for _, task := range tasks {
		if size := len(task.Description); size > higher {
			higher = size
		}
	}

	for _, task := range tasks {
		if status == "" {
			fmt.Printf("%d  | %s | %s | %s | %s\n", task.ID, task.Description, task.Status, task.CreatedAt, task.UpdatedAt)
		}
		if task.Status == status {
			fmt.Printf("%d  | %s | %s | %s | %s\n", task.ID, task.Description, task.Status, task.CreatedAt, task.UpdatedAt)
		}
	}
}

func UpdateTaskStatus(tasks []*Task, id int, status Status) []*Task {
	updatedTasks := []*Task{}
	updated := false
	for _, task := range tasks {
		if task.ID == id {
			task.Status = status
			task.UpdatedAt = time.Now()
			updated = true
		}
		updatedTasks = append(updatedTasks, task)
	}
	if !updated {
		fmt.Printf("ERROR: task id %d not found\n", id)
		os.Exit(1)
	}
	return updatedTasks
}

func UpdateTaskDescription(tasks []*Task, id int, description string) []*Task {
	updatedTasks := []*Task{}
	updated := false
	for _, task := range tasks {
		if task.ID == id {
			task.Description = description
			task.UpdatedAt = time.Now()
			updated = true
		}
		updatedTasks = append(updatedTasks, task)
	}
	if !updated {
		fmt.Printf("ERROR: task id %d not found\n", id)
		os.Exit(1)
	}
	return updatedTasks
}

func DeleteTask(tasks []*Task, id int) []*Task {
	filteredTasks := []*Task{}
	deleted := false
	for _, task := range tasks {
		if task.ID == id {
			deleted = true
			continue
		}
		filteredTasks = append(filteredTasks, task)
	}
	if !deleted {
		fmt.Printf("ERROR: task id %d not found\n", id)
		os.Exit(1)
	}
	return filteredTasks
}
