package server

import (
	"log"
	"net/http"
	"time"

	"github.com/sarrmatt/go1fl-sprint6-final-tpl/internal/handlers"
)

type Server struct {
	Logger *log.Logger
	HTTP   *http.Server
}

// New создаёт http-роутер , регистрирует хендлеры и возвращает настроенный сервер.
func New(logger *log.Logger) *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.IndexHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	return &Server{
		Logger: logger,
		HTTP: &http.Server{
			Addr:         ":8080",
			Handler:      mux,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
}
