package main

import (
	"fmt"
	"os"

	"github.com/andidu/go-final-1/pkg/api"
	"github.com/andidu/go-final-1/pkg/db"
	"github.com/andidu/go-final-1/pkg/server"
)

func main() {
	dbFileName := db.GetDbFileName()
	database, err := db.InitDb(dbFileName)
	if database != nil {
		defer database.Close()
	}
	if err != nil {
		return
	}
	db.SchDB = db.Scheduler{
		DB: database,
	}

	api.LocalPassword = os.Getenv("TODO_PASSWORD")

	port := server.GetPort()
	handler := api.CreateHandler()
	server := server.CreateServer(port, handler)

	err = server.ListenAndServe()
	if err != nil {
		fmt.Println("Unable to start service", err)
	}
}
