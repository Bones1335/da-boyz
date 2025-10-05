package main

import (
	"log"
	"net/http"

	"github.com/Bones1335/da-boyz/handlers"
)

func main() {
	const filepathRoot = "."
	const port = "7007"

	mux := http.NewServeMux()

	fsHandler := http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot+"/public/")))
	mux.Handle("/app/", fsHandler)

	mux.HandleFunc("/ws", handlers.HandleWebsocketConnection)

	go handlers.HandleMessages()

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Serving files from http://localhost:%s/app/\n", port)
	log.Fatal(srv.ListenAndServe())
}
