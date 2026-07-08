package api

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"

	"github.com/andidu/go-final-1/pkg/db"
	"github.com/andidu/go-final-1/pkg/model"
)

type OkPutTaskResponse struct{}

type ErrorPutTaskResponse struct {
	Err string `json:"error"`
}

func replyPutErr(response http.ResponseWriter, err string, status int) error {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)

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
		replyPutErr(response, err.Error(), http.StatusBadRequest)
	}

	intId, err := strconv.Atoi(task.ID)

	if err != nil || intId > math.MaxInt32 {
		replyPutErr(response, "Невалидный ID", http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		replyPutErr(response, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	err = checkDate(&task)
	if err != nil {
		replyPutErr(response, "Дата представлена в формате, отличном от 20060102", http.StatusBadRequest)
		return
	}

	err = db.SchDB.Update(task)

	if err != nil {
		replyPutErr(response, err.Error(), http.StatusInternalServerError)
		return
	}

	res := OkPutTaskResponse{}
	err = json.NewEncoder(response).Encode(res)
	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
