package server

import (
	"fmt"
	"net/http"
	"os"
)

func Start() error {
	Port := os.Getenv("TODO_PORT")
	if Port == "" {
		Port = "7540"
	}
	http.Handle("/", http.FileServer(http.Dir("web")))
	if err := http.ListenAndServe(":"+Port, nil); err != nil {
		return fmt.Errorf("cant open do shema: %w", err)
	}
	return nil
}
