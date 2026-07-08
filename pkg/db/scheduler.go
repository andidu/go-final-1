package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/andidu/go-final-1/pkg/model"
	"github.com/andidu/go-final-1/pkg/util"
)

var ErrInvalidArgumentsBothNonEmpty = errors.New("invalid arguments: both non empty")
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

func (sch Scheduler) GetLatest(search string, date time.Time) ([]model.Task, error) {
	if search != "" && !date.IsZero() {
		return nil, ErrInvalidArgumentsBothNonEmpty
	}
	var rows *sql.Rows
	var err error

	switch {
	case search != "":
		rows, err = sch.DB.Query("SELECT * FROM scheduler WHERE title LIKE :search OR comment LIKE :search ORDER BY date LIMIT :limit",
			sql.Named("search", "%"+search+"%"),
			sql.Named("limit", latestLimit),
		)
	case !date.IsZero():
		dbFormattedDate := date.Format(util.ProjectTimestampPattern)
		fmt.Println("Searching for ", dbFormattedDate)
		rows, err = sch.DB.Query("SELECT * FROM scheduler WHERE date = :date LIMIT :limit",
			sql.Named("date", dbFormattedDate),
			sql.Named("limit", latestLimit),
		)
	default:
		rows, err = sch.DB.Query("SELECT * FROM scheduler ORDER BY date LIMIT :limit",
			sql.Named("limit", latestLimit),
		)
	}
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

func (sch Scheduler) GetById(id int) (model.Task, error) {
	rows := sch.DB.QueryRow("SELECT * FROM scheduler WHERE id == :id",
		sql.Named("id", id),
	)

	task := model.Task{}
	err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return model.Task{}, err
	}

	return task, nil
}

func (sch Scheduler) Update(task model.Task) error {
	res, err := sch.DB.Exec("UPDATE scheduler SET title=:title, date=:date, comment=:comment, repeat=:repeat WHERE id == :id",
		sql.Named("id", task.ID),
		sql.Named("title", task.Title),
		sql.Named("date", task.Date),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("incorrect id for updating task")
	}

	return nil
}

func (sch Scheduler) DeleteById(id int) error {
	_, err := sch.DB.Exec("DELETE FROM scheduler WHERE id=:id",
		sql.Named("id", id),
	)

	return err
}
