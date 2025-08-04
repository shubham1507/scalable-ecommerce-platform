package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "notification-service is healthy!")
    })

    fmt.Println("✅ notification-service running on port 8006")
    log.Fatal(http.ListenAndServe(":8006", nil))
}
