FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY pkg/ ./pkg/
COPY services/asset-service/ ./services/asset-service/
COPY go.work go.work.sum* ./

WORKDIR /app/services/asset-service
RUN go build -o /asset-service .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /asset-service /asset-service
EXPOSE 8003
ENTRYPOINT ["/asset-service"]
