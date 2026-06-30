package api

import "net/http"

// Returns handler that works as file provider for ../../web
func CreateHandler() http.Handler {
	router := http.NewServeMux()
	router.Handle("/", http.FileServer(http.Dir("../../web")))
	return router
}
