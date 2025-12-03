package main

import (
	"go1f/pkg/db"
	"go1f/pkg/server"
	"log"
)

func main() {

	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal("Ошибка инициализации БД:", err)
	}

	if err := server.Run(); err != nil {
		log.Fatal("Error starting server:", err)
	}

}
