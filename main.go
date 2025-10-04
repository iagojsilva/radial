package main

import (
	"os"
	"fmt"
	"time"
	"encoding/json"
	"io"
)

const (
	COMMAND_ADD = "add";
	COMMAND_UPDATE = "update";
	COMMAND_DELETE = "delete";
	COMMAND_MARK_IN_PROGRESS = "mark-in-progress";
	COMMAND_MARK_DONE = "mark-in-done";
	COMMAND_LIST = "list";

	STATUS_TODO = "todo";
	STATUS_DONE = "done";
	STATUS_IN_PROGRESS = "in-progress";

	FILENAME = "tasks.json";
)

type Task struct {
	ID int `json:"id"`
	Description string `json:"description"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func NewTask(id int, description string) *Task {
	return &Task{
		ID: id,
		Description: description,
		Status: STATUS_TODO,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func LoadFile() *os.File {
	_, err := os.Stat(FILENAME)
	if err != nil {
		file, err = os.Create(FILENAME);
		CheckError(err)
	}

	file, err = os.OpenFile(FILENAME, os.O_RDWR, os.ModeAppend)
	CheckError(err)

	decoder := json.NewDecoder(file)
	task := &Task{}	
	for  {
		err := decoder.Decode(task); 
		if err != nil {
			if err == io.EOF {
				break
			}
			panic(err)
		}
		tasks = append(tasks, task)
	}

	return file
}

var file *os.File
var tasks = []*Task{}

func PersistToFile(task *Task) {
	rawTask, err := json.Marshal(task)
	CheckError(err)
	rawTask = append(rawTask, []byte("\n")...)
	_, err = file.Write(rawTask)
	CheckError(err)
}

func Persist(task *Task) {
	tasks = append(tasks, task)
	PersistToFile(task)
}

func main() {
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
		default:
			fmt.Printf("Command not implemented: %s\n", command)
	}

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
