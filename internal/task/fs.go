package task

import (
	"encoding/json"
	"io"
	"os"

	"task-cli/util"
)

func LoadTasksFromFile(filename string) []*Task {
	tasks := []*Task{}
	_, err := os.Stat(filename)
	if err != nil {
		_, err = os.Create(filename)
		util.CheckError(err)
	}

	file, err := os.OpenFile(filename, os.O_RDWR, os.ModeAppend)
	util.CheckError(err)

	decoder := json.NewDecoder(file)
	for {
		task := Task{}
		err := decoder.Decode(&task)
		if err != nil {
			if err == io.EOF {
				break
			}
			util.CheckError(err)
		}
		tasks = append(tasks, &task)
	}

	return tasks
}

func PersistToFile(filename string, tasks []*Task) {
	fileTrunc, err := os.OpenFile(filename, os.O_RDWR|os.O_TRUNC, os.ModeAppend)
	util.CheckError(err)
	for _, task := range tasks {
		rawTask, err := json.Marshal(task)
		util.CheckError(err)
		rawTask = append(rawTask, []byte("\n")...)
		_, err = fileTrunc.Write(rawTask)
		util.CheckError(err)
	}
}
