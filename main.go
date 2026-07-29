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
		log.Printf("Database initialization error %w", err)
		return
	}
	defer db.Close()

	server := server.StartServer()
	fmt.Println("Сервер начал работу", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Printf("Server operation error %w", err)
		return
	}
}
