package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/andidu/go-final-1/pkg/db"
	"github.com/andidu/go-final-1/pkg/model"
)

type OkPutTaskResponse struct{}

type ErrorPutTaskResponse struct {
	Err string `json:"error"`
}

func replyPutErr(response http.ResponseWriter, err string) error {
	response.Header().Set("Content-Type", "application/json")

	res := ErrorPutTaskResponse{
		Err: err,
	}
	return json.NewEncoder(response).Encode(res)
}

func putTaskHandler(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/json")

	var task model.Task
	err := json.NewDecoder(request.Body).Decode(&task)

	if err != nil {
		replyPutErr(response, err.Error())
	}

	intId, err := strconv.Atoi(task.ID)

	if err != nil || intId > 2147483647 {
		replyPutErr(response, "Невалидный ID")
		return
	}
	if task.Title == "" {
		replyPutErr(response, "Не указан заголовок задачи")
		return
	}

	err = checkDate(&task)
	if err != nil {
		replyPutErr(response, "Дата представлена в формате, отличном от 20060102")
		return
	}

	err = db.SchDB.Update(task)

	if err != nil {
		replyPutErr(response, err.Error())
		return
	}

	res := OkPutTaskResponse{}
	err = json.NewEncoder(response).Encode(res)
	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
