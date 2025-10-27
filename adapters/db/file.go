package db

import (
	"encoding/json"
	"os"

	t "task-cli/internal/task"
	"task-cli/util"
)

const filename = "tasks.json"

type FileDB struct {
	filename string
	file     *os.File
}

func NewFileDB(filename string) *FileDB {
	_, err := os.Stat(filename)

	file, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	util.CheckError(err)
	return &FileDB{
		filename,
		file,
	}
}

func (f *FileDB) SaveIO(task t.Task) error {
	rawTask, err := json.Marshal(task)
	if err != nil {
		return err
	}
	_, err = f.file.Write(append(rawTask, []byte("\n")...))
	if err != nil {
		return err
	}
	return nil
}
func (f *FileDB) PutIO(id int, task t.Task) error {
	return nil
}
func (f *FileDB) DeleteIO(id int) error {
	return nil
}
func (f *FileDB) GetIO(id int) (t.Task, error) {
	task := t.NewTask(1, "")
	return *task, nil
}
func (f *FileDB) GetAllIO() ([]t.Task, error) {
	return nil, nil
}
