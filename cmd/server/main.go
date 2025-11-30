package main

import (
    "GO_Project/internal/http"
)

func main() {
    router := http.NewRouter()
    http.StartServer(router)
}
