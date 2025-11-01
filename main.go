package main

import (
    "database/sql"
    "log"
    "net/http"
    "os"
    "time"

    _ "github.com/lib/pq"
    "go-url-shortener/handlers"
    "go-url-shortener/routes"
)

func main() {
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        log.Fatal("DATABASE_URL environment variable is required")
    }

    db, err := sql.Open("postgres", dsn)
    if err != nil {
        log.Fatalf("failed to open db: %v", err)
    }
    defer db.Close()

    // simple ping with timeout
    db.SetConnMaxLifetime(time.Minute * 5)
    if err := db.Ping(); err != nil {
        log.Fatalf("failed to ping db: %v", err)
    }

    handler := routes.Setup(db)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    srv := &http.Server{
        Addr:         ":" + port,
        Handler:      handler,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    log.Printf("starting server on %s", srv.Addr)
    if err := srv.ListenAndServe(); err != nil {
        log.Fatalf("server error: %v", err)
    }
}
