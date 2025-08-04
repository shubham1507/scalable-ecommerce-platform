# product-service/Dockerfile

FROM golang:1.22
WORKDIR /app

COPY go.mod .
# Remove or comment out this line:
# COPY go.sum .

COPY . .

RUN go mod tidy && go build -o main .

CMD ["./main"]
