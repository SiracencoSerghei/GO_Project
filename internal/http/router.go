package http

import (
    "github.com/gorilla/mux"
    "log"
    "net/http"
)

func NewRouter() *mux.Router {
    r := mux.NewRouter()
    r.HandleFunc("/ping", PingHandler).Methods("GET") // ping route
    r.HandleFunc("/", RootHandler).Methods("GET")     // root route
    return r
}

func StartServer(r *mux.Router) {
    log.Println("Server started on :8080")
    http.ListenAndServe(":8080", r)
}
