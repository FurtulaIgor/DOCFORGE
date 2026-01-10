package main

import (
	"fmt"
	"net/http"
	"os"
)

// Config holds application configuration
type Config struct {
	Port string
	Host string
}

// Server represents the HTTP server
type Server struct {
	config Config
	mux    *http.ServeMux
}

// NewServer creates a new server instance
func NewServer(config Config) *Server {
	return &Server{
		config: config,
		mux:    http.NewServeMux(),
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.mux.HandleFunc("/", s.handleHome)
	s.mux.HandleFunc("/health", s.handleHealth)

	addr := fmt.Sprintf("%s:%s", s.config.Host, s.config.Port)
	fmt.Printf("Server starting on %s\n", addr)
	return http.ListenAndServe(addr, s.mux)
}

// handleHome handles the home route
func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to Demo App!")
}

// handleHealth handles the health check route
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK")
}

func main() {
	config := Config{
		Port: getEnv("PORT", "8080"),
		Host: getEnv("HOST", "0.0.0.0"),
	}

	server := NewServer(config)
	if err := server.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Server failed: %v\n", err)
		os.Exit(1)
	}
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
