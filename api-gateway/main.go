package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "api-gateway is healthy!")
    })

    fmt.Println("✅ api-gateway running on port 8088")
    log.Fatal(http.ListenAndServe(":8088", nil))
}
