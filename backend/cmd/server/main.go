package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"

	_ "github.com/lib/pq"

	"github.com/jhanvi857/Shortify/backend/internal/config"
	"github.com/jhanvi857/Shortify/backend/internal/handler"
	"github.com/jhanvi857/Shortify/backend/internal/middleware"
	"github.com/jhanvi857/Shortify/backend/internal/repository"
	"github.com/jhanvi857/Shortify/backend/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("db not reachable: ", err)
	}
	if _, err := db.Exec(`ALTER TABLE urls ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ`); err != nil {
		log.Fatal("failed to ensure expires_at column: ", err)
	}

	repo := repository.NewURLRepo(db)
	svc := service.NewURLService(repo)
	h := handler.NewURLHandler(svc)

	userRepo := repository.NewUserRepo(db)
	authSvc := service.NewAuthService(userRepo)
	authH := handler.NewAuthHandler(authSvc, cfg.SessionSecret)

	mux := http.NewServeMux()

	// frontend
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, frontendPath("index.html"))
	})
	mux.HandleFunc("GET /styles.css", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, frontendPath("styles.css"))
	})
	mux.HandleFunc("GET /app.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, frontendPath("app.js"))
	})
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	// auth api
	mux.HandleFunc("POST /api/auth/signup", authH.Signup)
	mux.HandleFunc("POST /api/auth/login", authH.Login)
	mux.HandleFunc("POST /api/auth/logout", authH.Logout)
	mux.HandleFunc("GET /api/auth/me", authH.Me)

	// url api
	mux.HandleFunc("POST /api/shorten", h.Shorten)
	mux.HandleFunc("GET /api/urls", h.List)
	mux.HandleFunc("DELETE /api/urls", h.ClearAll)
	mux.HandleFunc("DELETE /api/urls/{code}", h.Delete)
	mux.HandleFunc("GET /{code}", h.Redirect)

	log.Println("listening on :" + cfg.Port)
	handlerChain := middleware.Logger(middleware.OptionalAuth(cfg.SessionSecret)(mux))
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handlerChain))
}

// frontendPath locates static assets whether the server starts from the repo root or backend/.
func frontendPath(name string) string {
	if _, err := os.Stat(name); err == nil {
		return name
	}
	return filepath.Join("..", name)
}
