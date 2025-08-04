# Start from the official Golang image
FROM golang:1.22

WORKDIR /app
COPY . .

RUN go mod tidy && go build -o main .

CMD ["./main"]
