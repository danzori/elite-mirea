package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/danzori/elite-mirea/internal/httpdemo"
)

func main() {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           httpdemo.NewHandler(httpdemo.NewStore()),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("сервер: http://localhost:8080")

	if err := server.ListenAndServe(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
