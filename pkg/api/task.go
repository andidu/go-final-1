package api

import (
	"net/http"
)

func taskHandler(response http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodPost:
		addTaskHandler(response, request)
	case http.MethodGet:
		getTaskHandler(response, request)
	case http.MethodPut:
		putTaskHandler(response, request)
	case http.MethodDelete:
		deleteTaskHandler(response, request)
	default:
		http.Error(response, "405 method not allowed", http.StatusMethodNotAllowed)
	}
}
