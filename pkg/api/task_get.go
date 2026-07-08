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

type OkGetTaskResponse = model.Task

type ErrorGetTaskResponse struct {
	Err string `json:"error"`
}

func getTaskHandler(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/json")

	var idStr = request.FormValue("id")
	var id, err = strconv.Atoi(idStr)

	if err != nil {
		response.WriteHeader(http.StatusBadRequest)
		res := ErrorGetTaskResponse{
			Err: err.Error(),
		}
		json.NewEncoder(response).Encode(res)
		return
	}
	if id > math.MaxInt32 {
		response.WriteHeader(http.StatusBadRequest)
		res := ErrorGetTaskResponse{
			Err: "Id out of bound",
		}
		json.NewEncoder(response).Encode(res)
		return
	}

	task, err := db.SchDB.GetById(id)

	if err != nil {
		response.WriteHeader(http.StatusInternalServerError)
		res := ErrorGetTaskResponse{
			Err: err.Error(),
		}
		json.NewEncoder(response).Encode(res)
		return
	}

	err = json.NewEncoder(response).Encode(task)
	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
