package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "product-service is healthy!")
    })

    fmt.Println("✅ product-service running on port 8002")
    log.Fatal(http.ListenAndServe(":8002", nil))
}
