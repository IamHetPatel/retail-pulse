FROM golang:1.23.3

WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o /app/worker_service ./worker/main.go
CMD ["/app/worker_service"]