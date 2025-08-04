package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "order-service is healthy!")
    })

    fmt.Println("✅ order-service running on port 8004")
    log.Fatal(http.ListenAndServe(":8004", nil))
}
