FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY pkg/ ./pkg/
COPY services/audit-service/ ./services/audit-service/
COPY go.work go.work.sum* ./

WORKDIR /app/services/audit-service
RUN go build -o /audit-service .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /audit-service /audit-service
ENTRYPOINT ["/audit-service"]
