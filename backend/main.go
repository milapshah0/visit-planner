package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	// Load .env if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; assuming environment variables are set")
	}

	// Connect to Database
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://planner_user:planner_password@localhost:5432/planner_db?sslmode=disable"
	}
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatal("Failed to open db:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping db:", err)
	}
	fmt.Println("Successfully connected to PostgreSQL!")

	// Initialize the Router
	r := chi.NewRouter()
	
	// Basic middlewares
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
	}))

	// API Routes
	r.Route("/api", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Server is healthy!"))
		})
		
		// TODO: Add Chatbot Azure OpenAI endpoint here
		// TODO: Add Trip/Holiday endpoints
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Starting backend server on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
