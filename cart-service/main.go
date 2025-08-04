package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "cart-service is healthy!")
    })

    fmt.Println("✅ cart-service running on port 8003")
    log.Fatal(http.ListenAndServe(":8003", nil))
}
