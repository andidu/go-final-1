package api

import (
	"encoding/json"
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
		res := ErrorDeleteTaskResponse{
			Err: err.Error(),
		}
		json.NewEncoder(response).Encode(res)
		return
	}

	err = db.SchDB.DeleteById(id)
	if err != nil {
		res := ErrorDeleteTaskResponse{
			Err: err.Error(),
		}
		json.NewEncoder(response).Encode(res)
		return
	}

	json.NewEncoder(response).Encode(OkDeleteTaskResponse{})
}
