#!/bin/bash

# Script: init-go-mod.sh
# Purpose: Initialize go.mod and tidy dependencies for all services

SERVICES=("user-service" "product-service" "cart-service" "order-service" "payment-service" "notification-service" "api-gateway")

for svc in "${SERVICES[@]}"; do
  echo "🔧 Processing $svc"
  cd "$svc"

  if [ ! -f go.mod ]; then
    echo "📄 Creating go.mod in $svc"
    go mod init github.com/yourusername/$svc
  else
    echo "✅ go.mod already exists in $svc"
  fi

  go mod tidy
  cd ..
done

echo "✅ All services are ready with go.mod and dependencies."

