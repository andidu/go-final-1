package api

import (
	"log"
	"net/http"
	"time"

	"github.com/andidu/go-final-1/pkg/util"
)

// Password value from environment. Used to verify user provided password
var LocalPassword string

// Returns handler that works as file provider for ../../web
func CreateHandler() http.Handler {
	router := http.NewServeMux()
	router.Handle("/", http.FileServer(http.Dir("web")))
	router.HandleFunc("/api/nextdate", nextDayHandler)
	router.HandleFunc("/api/task", auth(taskHandler))
	router.HandleFunc("/api/tasks", auth(tasksHandler))
	router.HandleFunc("/api/task/done", auth(taskDoneHandler))
	router.HandleFunc("/api/signin", signinHandler)
	return router
}

func nextDayHandler(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		response.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	nowParam := request.FormValue("now")
	repeat := request.FormValue("repeat")
	date := request.FormValue("date")
	now := time.Now()
	if nowParam != "" {
		nowParamValue, err := time.Parse(util.ProjectTimestampPattern, nowParam)
		if err != nil {
			response.WriteHeader(http.StatusInternalServerError)
			response.Write([]byte(err.Error()))
			return
		}
		now = nowParamValue
	}

	nextDate, err := NextDate(now, date, repeat)
	if err != nil {
		response.WriteHeader(http.StatusInternalServerError)
		response.Write([]byte(err.Error()))
		return
	}

	_, err = response.Write([]byte(nextDate))
	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
