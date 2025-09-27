package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	// Database connection string
	dbURL := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"))

	// Create a database connection pool
	dbpool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to create connection pool: %v", err)
	}
	defer dbpool.Close()

	// Check the database connection
	if err := dbpool.Ping(context.Background()); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}
	fmt.Println("Successfully connected to the database!")

	// Initialize the router
	r := chi.NewRouter()

	// Set up CORS middleware
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // Allow all origins for this example
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value for a preflight request
	}))

	// Define API endpoints
	r.Get("/api/users", getUsers(dbpool))

	// Start the server
	port := "8080"
	log.Printf("Starting server on port %s", port)
	http.ListenAndServe(":"+port, r)
}

func getUsers(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(context.Background(), "SELECT id, name FROM users")
		if err != nil {
			http.Error(w, "Database query failed", http.StatusInternalServerError)
			log.Printf("Query error: %v", err)
			return
		}
		defer rows.Close()

		var users []User
		for rows.Next() {
			var user User
			if err := rows.Scan(&user.ID, &user.Name); err != nil {
				http.Error(w, "Error scanning user data", http.StatusInternalServerError)
				return
			}
			users = append(users, user)
		}

		if rows.Err() != nil {
			http.Error(w, "Error iterating through rows", http.StatusInternalServerError)
			return
		}

		// Respond with JSON
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"users": %v}`, users)
	}
}
