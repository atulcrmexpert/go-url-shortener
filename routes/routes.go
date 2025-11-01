package routes

import (
    "database/sql"
    "github.com/gorilla/mux"
    "go-url-shortener/handlers"
)

func Setup(db *sql.DB) *mux.Router {
    r := mux.NewRouter()
    h := handlers.NewHandler(db)

    api := r.PathPrefix("/api").Subrouter()
    api.HandleFunc("/shorten", h.Shorten).Methods("POST")

    // redirect and stats
    r.HandleFunc("/s/{code}", h.Redirect).Methods("GET") // shorter redirect path at /s/{code}
    r.HandleFunc("/stats/{code}", h.Stats).Methods("GET")

    // root health
    r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
        w.Write([]byte("go-url-shortener is running"))
    })

    return r
}
