package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
	t "task-cli/internal/task"
	"task-cli/util"
)

type SQLiteDB struct {
	filepath string
	db       sql.DB
	tasks    []t.Task
}

func NewSQLiteDB(filepath string) *SQLiteDB {
	_, err := sql.Open("sqlite3", filepath)
	util.CheckError(err)

	// Create table if not exists

	// Get all tasks and populate, tasks
	return nil
}

func (sql *SQLiteDB) SaveIO(tasks []t.Task) error {
	return nil
}

func (sql *SQLiteDB) PutIO(id int, task t.Task) error {
	return nil
}

func (sql *SQLiteDB) AddIO(task t.Task) error {
	return nil
}
func (sql *SQLiteDB) DeleteIO(id int) error {
	return nil
}
func (sql *SQLiteDB) GetIO(id int) (*t.Task, bool, error) {
	return nil, false, nil
}
func (sql *SQLiteDB) GetAllIO() ([]t.Task, error) {
	return sql.tasks, nil
}

func (sql *SQLiteDB) Close() {
	sql.db.Close()
}
