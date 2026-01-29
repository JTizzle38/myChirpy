package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	// Create server mux
	mux := http.NewServeMux()
	apiCfg := &apiConfig{}

	// Create server properties
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Create the file server
	fileServer := http.FileServer(http.Dir("./static"))

	// Strip the /app prefix
	strippedFileServer := http.StripPrefix("/app", fileServer)

	// Server's endpoint handler - only needs to be registered once
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(strippedFileServer))

	//Server's endpoints with specified method types
	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("GET /metrics", apiCfg.metricsHandler)     // Use apiCfg method
	mux.HandleFunc("POST /reset", apiCfg.resetMetricsHandler) // Use apiCfg method

	// Listen and serve the server on localhost:8080
	log.Printf("Server is live and running on: %s", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// Below has the functionality to handle each of the endpoints

// / Middleware to increment file server hits
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

// POST /reset handler
func (cfg *apiConfig) resetMetricsHandler(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Metrics reset"))
}

// GET /metrics handler
func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, r *http.Request) {
	hits := cfg.fileserverHits.Load()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`
<html>
  <body>
    <p>Hits: %d</p>
  </body>
</html>
`, hits)))
}

// GET /healthz handler
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
