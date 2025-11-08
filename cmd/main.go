package main

import (
	"fmt"
	"os"
	"strconv"

	"task-cli/adapters/db"
	t "task-cli/internal/task"
	"task-cli/util"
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

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("ERROR: Not enough arguments, expected at least 2 args and got %d\n", len(os.Args))
		fmt.Printf("ERROR: Try %s list\n", os.Args[0])
		return
	}

	fileDB := db.NewFileDB("tasks.json")

	taskService := t.NewTaskService(fileDB)

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case COMMAND_ADD:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		description := args[0]

		tasks, err := taskService.GetAll()
		util.CheckError(err)

		id := t.GetLastID(tasks) + 1

		task := t.NewTask(id, description)
		taskService.Add(*task)

		fmt.Printf("INFO: Added task: %s\n", description)
		break
	case COMMAND_DELETE:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		util.CheckError(err)
		taskService.Delete(id)
		fmt.Printf("INFO: deleted task id: %d\n", id)
	case COMMAND_UPDATE:
		if argl := len(args); argl != 2 {
			fmt.Printf("ERROR: expected exactly 2 arguments, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		util.CheckError(err)

		description := args[1]

		taskp, found, err := taskService.Get(id)
		if !found {
			fmt.Printf("INFO: could not found task id: %d\n", id)
			os.Exit(0)
		}
		util.CheckError(err)

		task := t.UpdateTaskDescription(*taskp, description)
		err = taskService.Put(id, task)

		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_MARK_IN_PROGRESS:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		util.CheckError(err)

		taskp, found, err := taskService.Get(id)
		if !found {
			fmt.Printf("INFO: could not found task id: %d\n", id)
			os.Exit(0)
		}
		util.CheckError(err)

		task := t.UpdateTaskStatus(*taskp, t.STATUS_IN_PROGRESS)

		err = taskService.Put(id, task)
		util.CheckError(err)

		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_MARK_DONE:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		util.CheckError(err)

		taskp, found, err := taskService.Get(id)
		if !found {
			fmt.Printf("INFO: could not found task id: %d\n", id)
			os.Exit(0)
		}
		util.CheckError(err)

		task := t.UpdateTaskStatus(*taskp, t.STATUS_DONE)

		err = taskService.Put(id, task)
		util.CheckError(err)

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
			err := t.ValidateStatus(t.Status(status))
			util.CheckError(err)
		}
		taskss, err := taskService.GetAll()
		util.CheckError(err)
		t.ListTasks(taskss, status)
	default:
		fmt.Printf("Command not implemented: %s\n", command)
	}

}
