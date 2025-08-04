package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "user-service is healthy!")
    })

    fmt.Println("✅ user-service running on port 8001")
    log.Fatal(http.ListenAndServe(":8001", nil))
}
