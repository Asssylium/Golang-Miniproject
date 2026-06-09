# Multi-stage build for auth-service
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY pkg/ ./pkg/
COPY services/auth-service/ ./services/auth-service/
COPY go.work go.work.sum* ./

WORKDIR /app/services/auth-service
RUN go build -o /auth-service .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /auth-service /auth-service
EXPOSE 8001
ENTRYPOINT ["/auth-service"]
