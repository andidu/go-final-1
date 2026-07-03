package db

import (
	"database/sql"

	"github.com/andidu/go-final-1/pkg/model"
)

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
