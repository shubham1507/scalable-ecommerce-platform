#!/bin/bash

# Script: fix-dockerfiles.sh
# Purpose: Remove 'go mod init &&' from all Dockerfiles in microservices

SERVICES=("user-service" "product-service" "cart-service" "order-service" "payment-service" "notification-service" "api-gateway")

for svc in "${SERVICES[@]}"; do
  if [[ -f "$svc/Dockerfile" ]]; then
    echo "Fixing Dockerfile in $svc..."
    sed -i 's/go mod init && //g' "$svc/Dockerfile"
  else
    echo "Skipping $svc, no Dockerfile found."
  fi
done

echo "✅ All Dockerfiles updated."

