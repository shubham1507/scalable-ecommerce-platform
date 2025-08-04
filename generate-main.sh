#!/bin/bash

# Script to create main.go with /health endpoint in each service

declare -A SERVICES=(
  ["user-service"]=8001
  ["product-service"]=8002
  ["cart-service"]=8003
  ["order-service"]=8004
  ["payment-service"]=8005
  ["notification-service"]=8006
  ["api-gateway"]=8088
)

for svc in "${!SERVICES[@]}"; do
  PORT=${SERVICES[$svc]}
  FILE="$svc/main.go"

  echo "🔧 Generating $FILE on port $PORT"

  cat > "$FILE" <<EOF
package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "$svc is healthy!")
    })

    fmt.Println("✅ $svc running on port $PORT")
    log.Fatal(http.ListenAndServe(":$PORT", nil))
}
EOF

done

echo "✅ main.go files with /health route generated for all services."

