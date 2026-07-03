package db

import (
	"database/sql"

	"github.com/andidu/go-final-1/pkg/model"
)

var latestLimit = 25
var SchDB Scheduler

type Scheduler struct {
	DB *sql.DB
}

func (sch Scheduler) Insert(task *model.Task) (int64, error) {
	res, err := sch.DB.Exec("INSERT INTO scheduler (date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)",
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
	)

	if err != nil {
		return 0, nil
	}

	return res.LastInsertId()
}

func (sch Scheduler) GetLatest() ([]model.Task, error) {
	rows, err := sch.DB.Query("SELECT * FROM scheduler SORTED LIMIT :limit",
		sql.Named("limit", latestLimit),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task = make([]model.Task, 0)

	for rows.Next() {
		task := model.Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return tasks, err
}
