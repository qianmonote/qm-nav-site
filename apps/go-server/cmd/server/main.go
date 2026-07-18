package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	"github.com/qianmonote/qm-nav-site/go-server/internal/db"
	"github.com/qianmonote/qm-nav-site/go-server/internal/handler"
)

func main() {
	_ = godotenv.Load()
	ctx := context.Background()

	if os.Getenv("USE_LAMBDA") != "true" {
		if err := db.Connect(ctx); err != nil {
			log.Fatalf("database connection failed: %v", err)
		}
		defer db.Close()
	}

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", os.Getenv("CORS_ORIGIN")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	r.Get("/api/about", handler.GetAbout)

	r.Route("/api/todos", func(r chi.Router) {
		r.Get("/", handler.ListTodos)
		r.Post("/", handler.CreateTodo)
		r.Patch("/{id}", handler.UpdateTodo)
		r.Delete("/{id}", handler.DeleteTodo)
	})

	r.Route("/api/users", func(r chi.Router) {
		r.Get("/", handler.ListUsers)
	})

	port := os.Getenv("GO_PORT")
	if port == "" {
		port = "3002"
	}

	log.Printf("Go server listening on http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
