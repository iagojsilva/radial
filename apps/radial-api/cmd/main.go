package main

import (
	"fmt"
	"os"
	"strconv"

	"radial/adapters/db"
	s "radial/internal/server"
	t "radial/internal/task"
	"radial/util"
)

const (
	FILENAME = "tasks.json"

	COMMAND_ADD              = "add"
	COMMAND_UPDATE           = "update"
	COMMAND_DELETE           = "delete"
	COMMAND_MARK_IN_PROGRESS = "mark-in-progress"
	COMMAND_MARK_DONE        = "mark-done"
	COMMAND_LIST             = "list"
	COMMAND_SERVE            = "serve"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("ERROR: Not enough arguments, expected at least 2 args and got %d\n", len(os.Args))
		fmt.Printf("ERROR: Try %s list\n", os.Args[0])
		return
	}

	//TODO: File db is not compiling
	// db := db.NewFileDB("tasks.json")
	db := db.NewSQLiteDB("tasks.db")
	defer db.Close()

	taskService := t.NewTaskService(db)

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case COMMAND_ADD:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		description := args[0]

		taskService.Add(description)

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

		err = taskService.Update(id, &description, nil)

		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_MARK_IN_PROGRESS:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		util.CheckError(err)

		err = taskService.Update(id, nil, &t.STATUS_IN_PROGRESS)
		util.CheckError(err)

		fmt.Printf("INFO: updated task id: %d\n", id)
	case COMMAND_MARK_DONE:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		id, err := strconv.Atoi(args[0])
		util.CheckError(err)

		err = taskService.Update(id, nil, &t.STATUS_DONE)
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
		ListTasks(taskss, status)
	case COMMAND_SERVE:
		if argl := len(args); argl != 1 {
			fmt.Printf("ERROR: expected exactly 1 argument, got %d\n", argl)
			os.Exit(1)
		}
		port, err := strconv.Atoi(args[0])
		util.CheckError(err)

		endpoints := s.MakeTasksHandlers(taskService)

		err = s.Serve(port, endpoints)
		util.CheckError(err)

	default:
		fmt.Printf("Command not implemented: %s\n", command)
	}

}

func ListTasks(tasks []t.Task, status t.Status) {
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
