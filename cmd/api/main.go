package main

import (
	//"fmt"
	"errors"
	"github.com/BogdanFilippenko/Personal_Finans_Api/internal/httpapi"
	"log"
	"net/http"
	"time"
)

func main() {
	router := httpapi.NewRouter()

	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Starting HTTP server on %s", server.Addr)
	err := server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
