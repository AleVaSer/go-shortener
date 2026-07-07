package main

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"url-shortener/handlers"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("ошибка загрузки .env")
	}
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("не удалось подключиться:", err)
	}
	defer pool.Close()
	h := &handlers.DBHandler{Pool: pool}
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/shorten", h.Shorten)
	r.Get("/{code}", h.GetUrl)
	http.ListenAndServe(":8080", r)
}
