package http

import (
    "encoding/json"
    "net/http"
)

func PingHandler(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(map[string]string{"message": "pong"})
}

func RootHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Hello from root!"))
}
