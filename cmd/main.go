package main

import (
	"log"

	"github.com/sarrmatt/go1fl-sprint6-final-tpl/internal/server"
)

func main() {
	logger := log.Default()

	srv := server.New(logger)

	err := srv.HTTP.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
