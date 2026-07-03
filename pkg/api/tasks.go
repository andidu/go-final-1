package api

import (
	"encoding/json"
	"net/http"

	"github.com/andidu/go-final-1/pkg/db"
	"github.com/andidu/go-final-1/pkg/model"
)

type OkGetTasksResponse struct {
	Tasks []model.Task `json:"tasks"`
}

type ErrorGetTasksResponse struct {
	Err string `json:"error"`
}

func tasksHandler(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/json")

	tasks, err := db.SchDB.GetLatest()

	if err != nil {
		json.NewEncoder(response).Encode(
			ErrorGetTasksResponse{
				Err: err.Error(),
			},
		)

	}

	res := OkGetTasksResponse{
		Tasks: tasks,
	}
	json.NewEncoder(response).Encode(res)
}
