package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "payment-service is healthy!")
    })

    fmt.Println("✅ payment-service running on port 8005")
    log.Fatal(http.ListenAndServe(":8005", nil))
}
