package db

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	t "radial/internal/task"
	"radial/util"
)

const filename = "tasks.json"

type FileDB struct {
	filename string
	file     *os.File
	tasks    []t.Task
}

func NewFileDB(filename string) *FileDB {
	_, err := os.Stat(filename)

	file, err := os.OpenFile(filename, os.O_APPEND|os.O_RDWR|os.O_CREATE, 0644)
	util.CheckError(err)

	tasks := []t.Task{}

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
		tasks = append(tasks, task)
	}
	return &FileDB{
		filename,
		file,
		tasks,
	}
}

func (f *FileDB) SaveIO(tasks []t.Task) error {
	f.file.Truncate(0)
	for _, task := range tasks {
		rawTask, err := json.Marshal(task)
		if err != nil {
			return err
		}

		_, err = f.file.Write(append(rawTask, []byte("\n")...))
		if err != nil {
			return err
		}
	}
	return nil
}

func (f *FileDB) PutIO(id int, task t.Task) error {
	tasks := []t.Task{}
	for _, ftask := range f.tasks {
		if ftask.ID == id {
			tasks = append(tasks, task)
			continue
		}
		tasks = append(tasks, ftask)
	}
	err := f.SaveIO(tasks)
	return err
}

func (f *FileDB) AddIO(description string) (*t.Task, error) {
	id := getLastID(f.tasks) + 1
	task := t.NewTask(id, description)
	rawTask, err := json.Marshal(*task)
	if err != nil {
		return nil, err
	}
	_, err = f.file.Write(append(rawTask, []byte("\n")...))
	if err != nil {
		return nil, err
	}
	return task, nil
}
func (f *FileDB) DeleteIO(id int) error {
	tasks := []t.Task{}

	for _, task := range f.tasks {
		if task.ID == id {
			continue
		}
		tasks = append(tasks, task)
	}
	f.SaveIO(tasks)
	return nil
}
func (f *FileDB) GetIO(id int) (*t.Task, bool, error) {
	for _, task := range f.tasks {
		if task.ID == id {
			return &task, true, nil
		}
	}
	return nil, false, fmt.Errorf("Could not find task with id %d", id)
}
func (f *FileDB) GetAllIO() ([]t.Task, error) {
	return f.tasks, nil
}

func (f *FileDB) Close() {
	f.file.Close()
}

func getLastID(tasks []t.Task) int {
	if len(tasks) == 0 {
		return 0
	}
	return tasks[len(tasks)-1].ID
}
