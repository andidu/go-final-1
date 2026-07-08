package api

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/andidu/go-final-1/pkg/db"
	"github.com/andidu/go-final-1/pkg/model"
)

type ErrorTaskDoneResponse struct {
	Err string `json:"error"`
}

type OkTaskDoneResponse struct{}

func returnError(response http.ResponseWriter, err error, status int) bool {
	if err != nil {
		response.WriteHeader(status)

		res := ErrorTaskDoneResponse{
			Err: err.Error(),
		}
		json.NewEncoder(response).Encode(res)
		return true
	}
	return false
}

func taskDoneHandler(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		response.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	response.Header().Set("Content-Type", "application/json")

	var idStr = request.FormValue("id")
	var id, err = strconv.Atoi(idStr)
	if returnError(response, err, http.StatusBadRequest) {
		return
	}
	if id > math.MaxInt32 {
		response.WriteHeader(http.StatusBadGateway)
		res := ErrorGetTaskResponse{
			Err: "Id out of bound",
		}
		json.NewEncoder(response).Encode(res)
		return
	}

	task, err := db.SchDB.GetById(id)
	if returnError(response, err, http.StatusInternalServerError) {
		return
	}

	if task.Repeat == "" {
		err = db.SchDB.DeleteById(id)
		if !returnError(response, err, http.StatusInternalServerError) {
			json.NewEncoder(response).Encode(OkTaskDoneResponse{})
		}
		return
	}

	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if returnError(response, err, http.StatusInternalServerError) {
		return
	}

	err = db.SchDB.Update(model.Task{
		ID:      task.ID,
		Title:   task.Title,
		Date:    next,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	})
	if returnError(response, err, http.StatusInternalServerError) {
		return
	}

	err = json.NewEncoder(response).Encode(OkTaskDoneResponse{})
	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
