package main

import (
	"net/http"
	"split/internal/api"
)

func main() {
	webMux := http.NewServeMux()
	webMux.HandleFunc("GET /persons", api.ListAllPersons)
	webMux.HandleFunc("GET /transactions", api.ListAllTransactions)
	webMux.HandleFunc("POST /transactions/create", api.CreateTransaction)
	webMux.HandleFunc("PUT /transactions/{uuid}/delete", api.DeleteTransaction)
	// Serve Static Frontend
	webMux.Handle("/", http.FileServer(http.Dir("./frontend/dist")))

	// Start web server on 8080
	http.ListenAndServe("[::]:8080", api.CORSMiddleware(webMux))
}
