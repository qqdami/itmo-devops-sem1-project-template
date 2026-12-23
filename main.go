package main

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/gorilla/mux"
)

func main() {
	store, err := NewStore(databaseURL())
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer store.Close()

	router := mux.NewRouter()
	router.HandleFunc("/api/v0/prices", postPrices(store)).Methods(http.MethodPost)
	router.HandleFunc("/api/v0/prices", getPrices(store)).Methods(http.MethodGet)

	server := &http.Server{
		Addr:              ":" + env("APP_PORT", "8080"),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      2 * time.Minute,
	}

	log.Printf("listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func databaseURL() string {
	dsn := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			env("POSTGRES_USER", "validator"),
			env("POSTGRES_PASSWORD", "val1dat0r"),
		),
		Host:     net.JoinHostPort(env("POSTGRES_HOST", "localhost"), env("POSTGRES_PORT", "5432")),
		Path:     env("POSTGRES_DB", "project-sem-1"),
		RawQuery: "sslmode=disable",
	}
	return dsn.String()
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
