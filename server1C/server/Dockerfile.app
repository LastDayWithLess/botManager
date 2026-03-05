FROM golang:1.25-alpine AS builder

WORKDIR /server

COPY . .

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/app

FROM alpine:latest

WORKDIR /app

RUN mkdir -p /app/static && \
    chmod 755 /app/static

COPY --from=builder /server/.env .
COPY --from=builder /server/main .

EXPOSE 8080

CMD ["./main"]