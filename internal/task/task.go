package task

import (
	"fmt"
	"time"
)

type TaskDB interface {
	SaveIO(tasks []Task) error
	AddIO(description string) error
	UpdateIO(id int, description, status *string) error
	DeleteIO(id int) error
	GetIO(id int) (*Task, bool, error)
	GetAllIO() ([]Task, error)
	Close()
}

type TaskService struct {
	TaskDB
}

func NewTaskService(taskDB TaskDB) *TaskService {
	return &TaskService{
		TaskDB: taskDB,
	}
}

func (ts *TaskService) Save(tasks []Task) error {
	fmt.Println("Saving tasks")
	return ts.SaveIO(tasks)
}

func (ts *TaskService) Add(description string) error {
	return ts.AddIO(description)
}

func (ts *TaskService) Update(id int, description, status *string) error {
	fmt.Printf("Replacing task with ID: %d\n", id)
	return ts.UpdateIO(id, description, status)
}

func (ts *TaskService) Delete(id int) error {
	fmt.Printf("Deleting task with ID: %d\n", id)
	return ts.DeleteIO(id)
}

func (ts *TaskService) Get(id int) (*Task, bool, error) {
	fmt.Printf("Getting task with ID: %d\n", id)
	task, found, err := ts.GetIO(id)
	return task, found, err
}

func (ts *TaskService) GetAll() ([]Task, error) {
	fmt.Printf("Getting all tasks\n")
	return ts.GetAllIO()
}

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func NewRawTask(id int, description, status string, createdAt, updatedAt time.Time) Task {
	return Task{
		ID:          id,
		Description: description,
		Status:      status,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}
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

func ListTasks(tasks []Task, status Status) {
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

func UpdateTaskStatus(task Task, status Status) Task {
	task.Status = status
	task.UpdatedAt = time.Now()
	return task
}

func UpdateTaskDescription(task Task, description string) Task {
	task.Description = description
	task.UpdatedAt = time.Now()
	return task
}

type Status = string

var (
	STATUS_TODO        = "todo"
	STATUS_DONE        = "done"
	STATUS_IN_PROGRESS = "in-progress"
)

func ValidateStatus(status Status) error {
	if status != STATUS_DONE && status != STATUS_TODO && status != STATUS_IN_PROGRESS {
		return fmt.Errorf("Status: %s, is not valid", status)
	}
	return nil
}

func GetLastID(tasks []Task) int {
	if len(tasks) == 0 {
		return 0
	}
	return tasks[len(tasks)-1].ID
}
