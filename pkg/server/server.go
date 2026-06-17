package server

import (
	"log"
	"net/http"
	"os"
	"todo/pkg/api"
)

func Run() {

	api.Init()

	webDir := "web"

	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
