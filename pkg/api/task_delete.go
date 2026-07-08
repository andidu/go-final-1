package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/andidu/go-final-1/pkg/db"
)

type ErrorDeleteTaskResponse struct {
	Err string `json:"error"`
}

type OkDeleteTaskResponse struct{}

func deleteTaskHandler(response http.ResponseWriter, request *http.Request) {
	response.Header().Set("Content-Type", "application/json")

	var idStr = request.FormValue("id")
	var id, err = strconv.Atoi(idStr)

	if err != nil {
		response.WriteHeader(http.StatusBadRequest)
		res := ErrorDeleteTaskResponse{
			Err: err.Error(),
		}
		json.NewEncoder(response).Encode(res)
		return
	}

	err = db.SchDB.DeleteById(id)
	if err != nil {
		response.WriteHeader(http.StatusInternalServerError)
		res := ErrorDeleteTaskResponse{
			Err: err.Error(),
		}
		json.NewEncoder(response).Encode(res)
		return
	}

	err = json.NewEncoder(response).Encode(OkDeleteTaskResponse{})
	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
