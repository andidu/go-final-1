package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/andidu/go-final-1/pkg/db"
	"github.com/andidu/go-final-1/pkg/model"
	"github.com/andidu/go-final-1/pkg/util"
)

type OkPostTaskResponse struct {
	ID int64 `json:"id"`
}

type ErrorPostTaskResponse struct {
	Err string `json:"error"`
}

func addTaskHandler(response http.ResponseWriter, request *http.Request) {
	var task model.Task
	err := json.NewDecoder(request.Body).Decode(&task)
	if err != nil {
		replyErr(response, "ошибка десериализации JSON", http.StatusInternalServerError)
		return
	}

	if task.Title == "" {
		replyErr(response, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	err = checkDate(&task)
	if err != nil {
		replyErr(response, "Дата представлена в формате, отличном от 20060102", http.StatusBadRequest)
		return
	}

	id, err := AddTask(&task)
	if err != nil {
		replyErr(response, "Правило повторения указано в неправильном формате", http.StatusBadRequest)
	}

	err = replyOK(response, id)
	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func replyOK(response http.ResponseWriter, id int64) error {
	response.Header().Set("Content-Type", "application/json")

	res := OkPostTaskResponse{
		ID: id,
	}
	return json.NewEncoder(response).Encode(res)
}

func replyErr(response http.ResponseWriter, err string, status int) error {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)

	res := ErrorPostTaskResponse{
		Err: err,
	}
	return json.NewEncoder(response).Encode(res)
}

func checkDate(task *model.Task) error {
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(util.ProjectTimestampPattern)
	}

	t, err := time.Parse(util.ProjectTimestampPattern, task.Date)
	if err != nil {
		return err
	}

	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}

		if now.Truncate(time.Hour * 24).After(t) {
			task.Date = next
		}
	} else {
		if now.After(t) {
			task.Date = now.Format(util.ProjectTimestampPattern)
		}
	}
	return nil
}

func AddTask(task *model.Task) (int64, error) {
	return db.SchDB.Insert(task)
}
