package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	t "task-cli/internal/task"
)

const (
	FILENAME = "tasks.json"

	COMMAND_ADD              = "add"
	COMMAND_UPDATE           = "update"
	COMMAND_DELETE           = "delete"
	COMMAND_MARK_IN_PROGRESS = "mark-in-progress"
	COMMAND_MARK_DONE        = "mark-done"
	COMMAND_LIST             = "list"
)

func LoadTasksFromFile() []*t.Task {
	tasks := []*t.Task{}
	_, err := os.Stat(FILENAME)
	if err != nil {
		file, err = os.Create(FILENAME)
		CheckError(err)
	}

	file, err = os.OpenFile(FILENAME, os.O_RDWR, os.ModeAppend)
	CheckError(err)

	decoder := json.NewDecoder(file)
	for {
		task := t.Task{}
		err := decoder.Decode(&task)
		if err != nil {
			if err == io.EOF {
				break
			}
			panic(err)
		}
		tasks = append(tasks, &task)
	}

	return tasks
}

var file *os.File
var tasks = []*t.Task{}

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

func Persist(task *t.Task) {
	tasks = append(tasks, task)
	PersistToFile()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("ERROR: Not enough arguments, expected at least 2 args and got %d\n", len(os.Args))
		fmt.Printf("ERROR: Try %s list\n", os.Args[0])
		return
	}

	tasks = LoadTasksFromFile()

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
		task := t.NewTask(id, description)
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
		tasks = t.DeleteTask(tasks, id)
		PersistToFile()
		fmt.Printf("INFO: deleted task id: %d\n", id)
	case COMMAND_UPDATE:
		if argl := len(args); argl != 2 {
			fmt.Printf("ERROR: expected exactly 2 arguments, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		CheckError(err)

		description := args[1]
		tasks = t.UpdateTaskDescription(tasks, id, description)
		PersistToFile()
		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_MARK_IN_PROGRESS:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		CheckError(err)

		tasks = t.UpdateTaskStatus(tasks, id, t.STATUS_IN_PROGRESS)
		PersistToFile()
		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_MARK_DONE:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		CheckError(err)

		tasks = t.UpdateTaskStatus(tasks, id, t.STATUS_DONE)
		PersistToFile()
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
			err := ValidateStatus(t.Status(status))
			CheckError(err)
		}
		t.ListTasks(tasks, status)
	default:
		fmt.Printf("Command not implemented: %s\n", command)
	}

}

func ValidateStatus(status t.Status) error {
	if status != t.STATUS_DONE && status != t.STATUS_TODO && status != t.STATUS_IN_PROGRESS {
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
