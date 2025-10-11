package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

type Status = string

const (
	TODO        Status = "todo"
	IN_PROGRESS Status = "in-progress"
	DONE        Status = "done"
)

const (
	COMMAND_ADD              = "add"
	COMMAND_UPDATE           = "update"
	COMMAND_DELETE           = "delete"
	COMMAND_MARK_IN_PROGRESS = "mark-in-progress"
	COMMAND_MARK_DONE        = "mark-done"
	COMMAND_LIST             = "list"

	STATUS_TODO        = "todo"
	STATUS_DONE        = "done"
	STATUS_IN_PROGRESS = "in-progress"

	FILENAME = "tasks.json"
)

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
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

func LoadFile() *os.File {
	_, err := os.Stat(FILENAME)
	if err != nil {
		file, err = os.Create(FILENAME)
		CheckError(err)
	}

	file, err = os.OpenFile(FILENAME, os.O_RDWR, os.ModeAppend)
	CheckError(err)

	decoder := json.NewDecoder(file)
	for {
		task := Task{}
		err := decoder.Decode(&task)
		if err != nil {
			if err == io.EOF {
				break
			}
			panic(err)
		}
		tasks = append(tasks, &task)
	}

	return file
}

var file *os.File
var tasks = []*Task{}

func PersistToFile() {
	fileTrunc, err := os.OpenFile(FILENAME, os.O_RDWR|os.O_TRUNC, os.ModeAppend)
	CheckError(err)
	for _, task := range tasks {
		rawTask, err := json.Marshal(task)
		CheckError(err)
		rawTask = append(rawTask, []byte("\n")...)
		_, err = fileTrunc.Write(rawTask)
		CheckError(err)
	}
}

func UpdateTaskStatus(id int, status Status) {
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
	tasks = updatedTasks
	PersistToFile()
}

func UpdateTaskDescription(id int, description string) {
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
	tasks = updatedTasks
	PersistToFile()
}

func DeleteTask(id int) {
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
	tasks = filteredTasks
	PersistToFile()
}

func Persist(task *Task) {
	tasks = append(tasks, task)
	PersistToFile()
}

func ListTasks(status Status) {
	higher := 0
	for _, task := range tasks {
		if size := len(task.Description); size > higher {
			higher = size
		}
	}

	// TODO: Implement proper table rendering
	//fmt.Printf("ID  | Description | Status | CreatedAt | UpdatedAt\n")

	for _, task := range tasks {
		if status == "" {
			fmt.Printf("%d  | %s | %s | %s | %s\n", task.ID, task.Description, task.Status, task.CreatedAt, task.UpdatedAt)
		}
		if task.Status == status {
			fmt.Printf("%d  | %s | %s | %s | %s\n", task.ID, task.Description, task.Status, task.CreatedAt, task.UpdatedAt)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("ERROR: Not enough arguments, expected at least 2 args and got %d\n", len(os.Args))
		fmt.Printf("ERROR: Try %s list\n", os.Args[0])
		return
	}

	LoadFile()

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case COMMAND_ADD:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		description := args[0]
		id := GetLastID() + 1
		task := NewTask(id, description)
		Persist(task)
		fmt.Printf("INFO: Added task: %s\n", description)
		break
	case COMMAND_DELETE:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		CheckError(err)
		DeleteTask(id)
		fmt.Printf("INFO: deleted task id: %d\n", id)
	case COMMAND_UPDATE:
		if argl := len(args); argl != 2 {
			fmt.Printf("ERROR: expected exactly 2 arguments, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		CheckError(err)

		description := args[1]
		UpdateTaskDescription(id, description)
		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_MARK_IN_PROGRESS:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		CheckError(err)

		UpdateTaskStatus(id, IN_PROGRESS)
		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_MARK_DONE:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		CheckError(err)

		UpdateTaskStatus(id, DONE)
		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_LIST:
		argl := len(args)
		if argl > 1 {
			fmt.Printf("ERROR: expected at max 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		status := ""
		if argl == 1 {
			status = args[0]
			err := ValidateStatus(Status(status))
			CheckError(err)
		}
		ListTasks(status)
	default:
		fmt.Printf("Command not implemented: %s\n", command)
	}

}

func ValidateStatus(status Status) error {
	if status != DONE && status != TODO && status != IN_PROGRESS {
		return fmt.Errorf("Status: %s, is not valid", status)
	}
	return nil
}

func CheckError(err error) {
	if err != nil {
		panic(err)
	}
}

func GetLastID() int {
	if len(tasks) == 0 {
		return 0
	}
	return tasks[len(tasks)-1].ID
}
