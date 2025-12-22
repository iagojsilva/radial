package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	t "radial/internal/task"
	"radial/util"
)

type SQLiteDB struct {
	filepath string
	db       *sql.DB
}

const createTasksTableStmt = `
   CREATE TABLE IF NOT EXISTS tasks ( 
     description VARCHAR(40) NOT NULL, 
     status      VARCHAR(40) NOT NULL, 
     createdAt   TIMESTAMP NOT NULL,
     updatedAt   TIMESTAMP NOT NULL 
 )`

const GetAllTasksStmt = "SELECT rowid, description, status, createdAt, updatedAt FROM tasks"
const GetOneTaskStmt = "SELECT rowid, description, status, createdAt, updatedAt FROM tasks WHERE rowid = ?"
const DeleteOneTaskStmt = "DELETE FROM tasks WHERE rowid = ?"
const InsertOneTaskStmt = "INSERT INTO tasks(description, status, createdAt, updatedAt) values(?, ?, ?, ?)"

func NewSQLiteDB(filepath string) *SQLiteDB {
	db, err := sql.Open("sqlite3", filepath)
	util.CheckError(err)

	// Create table if not exists
	_, err = db.Exec(createTasksTableStmt)
	util.CheckError(err)

	return &SQLiteDB{
		filepath,
		db,
	}
}

func (sql *SQLiteDB) SaveIO(tasks []t.Task) error {
	return nil
}

func (sql *SQLiteDB) UpdateIO(id int, description, status *string) error {
	// TODO: Refactor this into a query builder
	UpdateOneTaskStmt := "UPDATE tasks SET "
	if status == nil && description == nil {
		return errors.New("Both descriptions and status can't be nil")
	}
	if description != nil {
		UpdateOneTaskStmt += fmt.Sprintf("description = '%s', ", *description)
	}
	if status != nil {
		UpdateOneTaskStmt += fmt.Sprintf("status = '%s', ", *status)
	}
	// TODO: .Unix is adding +3 to the hours
	UpdateOneTaskStmt += fmt.Sprintf("updatedAt = %d ", time.Now().Unix())
	UpdateOneTaskStmt += fmt.Sprintf("WHERE rowid = %d", id)

	_, err := sql.db.Exec(UpdateOneTaskStmt)
	util.CheckError(err)

	return nil
}

func (sql *SQLiteDB) AddIO(description string) (*t.Task, error) {
	tx, err := sql.db.Begin()
	util.CheckError(err)

	stmt, err := tx.Prepare(InsertOneTaskStmt)
	util.CheckError(err)
	defer stmt.Close()

	r, err := stmt.Exec(description, t.STATUS_TODO, time.Now(), time.Now())
	util.CheckError(err)

	err = tx.Commit()
	util.CheckError(err)

	taskID, err := r.LastInsertId()
	util.CheckError(err)

	// TODO: Avoid this get query - try sqlite returning stmt: https://sqlite.org/lang_returning.html
	task, found, err := sql.GetIO(int(taskID))
	util.CheckError(err)
	if found {
		return task, nil
	}

	return nil, err
}
func (sql *SQLiteDB) DeleteIO(id int) error {
	tx, err := sql.db.Begin()
	util.CheckError(err)

	stmt, err := tx.Prepare(DeleteOneTaskStmt)
	util.CheckError(err)
	defer stmt.Close()

	_, err = stmt.Exec(id)
	util.CheckError(err)

	err = tx.Commit()
	util.CheckError(err)

	return nil
}

// TODO: Re-check if found is needed here
func (sql *SQLiteDB) GetIO(id int) (*t.Task, bool, error) {
	stmt, err := sql.db.Prepare(GetOneTaskStmt)
	if err != nil {
		return nil, false, err
	}
	defer stmt.Close()

	var rowid int
	var description string
	var status string
	var createdAt time.Time
	var updatedAt time.Time

	err = stmt.QueryRow(fmt.Sprintf("%d", id)).Scan(&rowid, &description, &status, &createdAt, &updatedAt)
	if err != nil {
		return nil, false, err
	}

	task := t.NewRawTask(rowid, description, status, createdAt, updatedAt)

	return &task, true, nil
}
func (sql *SQLiteDB) GetAllIO() ([]t.Task, error) {
	tasks := []t.Task{}
	rows, err := sql.db.Query(GetAllTasksStmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var description string
		var status string
		var createdAt time.Time
		var updatedAt time.Time

		err = rows.Scan(&id, &description, &status, &createdAt, &updatedAt)
		util.CheckError(err)
		// fmt.Println(id, description, status, createdAt, updatedAt)
		task := t.NewRawTask(id, description, status, createdAt, updatedAt)
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (sql *SQLiteDB) Close() {
	sql.db.Close()
}
