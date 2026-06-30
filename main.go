package main

import (
	"fmt"

	"github.com/andidu/go-final-1/pkg/api"
	"github.com/andidu/go-final-1/pkg/db"
	"github.com/andidu/go-final-1/pkg/server"
)

func main() {
	dbFileName := db.GetDbFileName()
	if db.InitDb(dbFileName) != nil {
		return
	}

	port := server.GetPort()
	handler := api.CreateHandler()
	server := server.CreateServer(port, handler)

	var err = server.ListenAndServe()
	if err != nil {
		fmt.Println("Unable to start service", err)
	}
}
