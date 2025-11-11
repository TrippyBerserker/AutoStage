package main

import (
	"AutoStage/internal/analyzer"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"AutoStage/internal/generator"
	"AutoStage/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	if err := config.LoadStackSignatures(); err != nil {
	log.Fatal("failed to load signatures:", err)
	}
	fmt.Println("stack signatures loaded ")
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(cors.Handler(cors.Options{
    AllowedOrigins:   []string{"http://localhost:5173"},
    AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
    AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
    ExposedHeaders:   []string{"Link"},
    AllowCredentials: false,
    MaxAge:           300,
	}))

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "pong")
	})

	r.Post("/analyze", func(w http.ResponseWriter, r *http.Request) {
		type Req struct {
			Repo string `json:"repo"`
		}
		var body Req
		_ = json.NewDecoder(r.Body).Decode(&body)

		results, err := analyzer.AnalyzeRepoDynamic(body.Repo)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		json.NewEncoder(w).Encode(map[string]any{
			"stacks": results,
		})
	})

	r.Post("/generate", func(w http.ResponseWriter, r *http.Request) {
		type Req struct {
			Stack string `json:"stack"`
		}
		var body Req
		json.NewDecoder(r.Body).Decode(&body)

		df := generator.DockerfileFor(body.Stack)
		ga := generator.GitHubActionsFor(body.Stack)

		json.NewEncoder(w).Encode(map[string]string{
			"dockerfile":  df,
			"github_workflow": ga,
		})
	})

	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}