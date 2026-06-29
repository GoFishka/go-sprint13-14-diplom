package main

import (
	"fmt"
	"log"

	"go-sprint13-14-diplom/pkg/db"
	"go-sprint13-14-diplom/pkg/server"
)


func main() {
	fmt.Println("Инициализация базы данных")
	if err := db.Init(); err != nil {
		log.Fatal("Database initialization error %w", err)
		return
	}
	defer db.Close()

	fmt.Println("Сервер начал работу")
	server := server.StartServer()
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server operation error %w", err)
		return
	}
}