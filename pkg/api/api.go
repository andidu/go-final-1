package api

import (
	"net/http"
	"time"

	"github.com/andidu/go-final-1/pkg/util"
)

// Returns handler that works as file provider for ../../web
func CreateHandler() http.Handler {
	router := http.NewServeMux()
	router.Handle("/", http.FileServer(http.Dir("web")))
	router.HandleFunc("/api/nextdate", nextDayHandler)
	router.HandleFunc("/api/task", taskHandler)
	router.HandleFunc("/api/tasks", tasksHandler)
	router.HandleFunc("/api/task/done", taskDoneHandler)
	return router
}

func nextDayHandler(response http.ResponseWriter, request *http.Request) {
	nowParam := request.FormValue("now")
	repeat := request.FormValue("repeat")
	date := request.FormValue("date")
	now := time.Now()
	if nowParam != "" {
		nowParamValue, err := time.Parse(util.ProjectTimestampPattern, nowParam)
		if err != nil {
			response.Write([]byte(err.Error()))
		}
		now = nowParamValue
	}

	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		response.Write([]byte(err.Error()))
	}

	response.Write([]byte(nextDate))
}
