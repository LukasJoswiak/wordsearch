package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"

	"github.com/LukasJoswiak/wordsearch/app"
	"github.com/LukasJoswiak/wordsearch/handlers"
)

func main() {
	addr := cmp.Or(os.Getenv("WORDSEARCH_ADDR"), "127.0.0.1:8080")
	dbPath := cmp.Or(os.Getenv("WORDSEARCH_DB"), "wordsearch.db")
	if err := run(addr, dbPath); err != nil {
		log.Fatal(err)
	}
}

func run(addr, dbPath string) error {
	application, err := app.New(dbPath)
	if err != nil {
		return err
	}
	defer application.Close()

	router := mux.NewRouter()
	handlers.New(application).Init(router)
	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	log.Printf("Starting server on %s", addr)
	return server.ListenAndServe()
}
