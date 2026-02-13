package main

import (
	"log"
	"os"

	"github.com/sleepy-3/final-proj/pack/api"
	"github.com/sleepy-3/final-proj/pack/db"
	"github.com/sleepy-3/final-proj/pack/server"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.CloseDB()

	api.Init()

	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}
