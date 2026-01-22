package main

import (
	"api/src/apihttp"
	"log"
	"net/http"
	"time"
)

const PORT = ":8080"

func main() {
	router := apihttp.NewRouter()

	srv := &http.Server{
		Addr:         PORT,
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Listening on %s", PORT)
	log.Fatal(srv.ListenAndServe())

}
