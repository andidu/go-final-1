package server

import (
	"net/http"
	"os"
	"time"
)

var defaultPort = "7540"
var portOverrideKey = "TODO_PORT"

// Returns server initialized with provided port and handler
func CreateServer(port string, handler http.Handler) *http.Server {
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return server
}

// Returns either default port of env var if present.
func GetPort() string {
	portOverride := os.Getenv(portOverrideKey)
	port := defaultPort
	if portOverride != "" {
		port = portOverride
	}
	return port
}
