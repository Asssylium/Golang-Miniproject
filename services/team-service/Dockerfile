FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY pkg/ ./pkg/
COPY services/team-service/ ./services/team-service/
COPY go.work go.work.sum* ./

WORKDIR /app/services/team-service
RUN go build -o /team-service .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /team-service /team-service
EXPOSE 8002
ENTRYPOINT ["/team-service"]
