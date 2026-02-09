FROM golang:1.23.3

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o /app/server ./api-server/main.go

EXPOSE 8080
CMD ["/app/server"]