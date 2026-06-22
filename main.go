package main

import (
	"log"
	"todo/pkg/db"
	"todo/pkg/server"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal(err)
	}

	server.Run()
}
