package main

import (
	"log"
	"net/http"
	"split/internal/api"
	"split/internal/store"
)

func main() {
	if err := store.Init(); err != nil {
		log.Fatalf("Failed to initialise store: %v", err)
	}
	defer store.Close()

	webMux := http.NewServeMux()
	webMux.HandleFunc("GET /persons", api.ListAllPersons)
	webMux.HandleFunc("POST /persons/create", api.CreatePerson)
	webMux.HandleFunc("PUT /persons/{slug}/delete", api.DeletePerson)
	webMux.HandleFunc("GET /transactions", api.ListAllTransactions)
	webMux.HandleFunc("POST /transactions/create", api.CreateTransaction)
	webMux.HandleFunc("PUT /transactions/{uuid}/delete", api.DeleteTransaction)
	// Serve Static Frontend
	webMux.Handle("/", http.FileServer(http.Dir("./frontend/dist")))

	// Start web server on 8080. ListenAndServe only returns on failure (e.g. the
	// port is already in use), so log the error instead of exiting silently.
	log.Println("Listening on :8080")
	if err := http.ListenAndServe(":8080", api.CORSMiddleware(webMux)); err != nil {
		log.Fatalf("Server stopped: %v", err)
	}
}
