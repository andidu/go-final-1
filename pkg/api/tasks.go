package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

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
	rawSearch := request.FormValue("search")
	var search string
	var date time.Time

	response.Header().Set("Content-Type", "application/json")

	time, err := time.Parse("02.01.2006", rawSearch)
	if err == nil {
		date = time
	} else {
		search = rawSearch
	}

	tasks, err := db.SchDB.GetLatest(search, date)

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
	err = json.NewEncoder(response).Encode(res)
	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
