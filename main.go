package main

import (
	"net/http"
)

func main() {
	webMux := http.NewServeMux()
	// Serve Static Frontend
	webMux.Handle("/", http.FileServer(http.Dir("./frontend/dist")))

	// Start web server on 8080
	http.ListenAndServe("[::]:8080", api.CORSMiddleware(webMux))
}
