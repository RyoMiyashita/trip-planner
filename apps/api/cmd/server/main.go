package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/miyazi/trip-planner/apps/api/internal/config"
	"github.com/miyazi/trip-planner/apps/api/internal/handler"
	"github.com/miyazi/trip-planner/apps/api/internal/infrastructure/db"
	"github.com/miyazi/trip-planner/apps/api/internal/middleware"
	"github.com/miyazi/trip-planner/apps/api/internal/ogen"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	database, err := db.New(cfg)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("db close: %v", err)
		}
	}()

	h := handler.New(database, cfg)
	secHandler := middleware.NewSecurityHandler(cfg.JWTSecret)

	srv, err := ogen.NewServer(h, secHandler)
	if err != nil {
		log.Fatalf("ogen.NewServer: %v", err)
	}

	withCORS := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	addr := net.JoinHostPort(cfg.ServerHost, cfg.ServerPort)
	fmt.Printf("Server starting on %s\n", addr)
	if err := http.ListenAndServe(addr, middleware.RequestLogging(withCORS(srv))); err != nil {
		log.Fatal(err)
	}
}
