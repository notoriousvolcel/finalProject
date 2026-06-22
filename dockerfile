FROM golang:1.25 AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=1 GOOS=linux go build -o todo .

FROM alpine:latest
WORKDIR /app
RUN apk add --no-cache ca-certificates sqlite-libs
COPY --from=builder /app/todo .
COPY web ./web
ENV TODO_PORT=7540
CMD ["./todo"]