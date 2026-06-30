package server

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"go-sprint13-14-diplom/pkg/api"
	"go-sprint13-14-diplom/pkg/settings"
)

func StartServer() *http.Server {
	webDir := settings.WebDir
	port := settings.DefaultPort
	todoPort := os.Getenv("TODO_PORT")

	if todoPort != "" {
		todoPortValue, err := strconv.Atoi(todoPort)
		if err == nil {
			if todoPortValue >= 0 && todoPortValue <= 65535 {
				port = todoPort
			}
		}
	}

	chiR := chi.NewRouter()

	fileServer := http.FileServer(http.Dir(webDir))
	chiR.Handle("/*", fileServer)

	api.Init(chiR)

	server := &http.Server{
		Addr:         "0.0.0.0:" + port,
		Handler:      chiR,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
		ErrorLog:     log.New(os.Stderr, "server: ", log.LstdFlags|log.Lshortfile),
	}

	return server
}
