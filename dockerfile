FROM golang:1.22 AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=1 GOOS=linux go build -o todo .

FROM ubuntu:latest
WORKDIR /app
RUN apt-get update && apt-get install -y ca-certificates libsqlite3-0 && rm -rf /var/lib/apt/lists/*
COPY --from=builder /app/todo .
COPY web ./web
EXPOSE 7540
ENV TODO_PORT=7540
CMD ["./todo"]