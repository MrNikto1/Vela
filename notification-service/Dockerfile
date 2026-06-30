FROM golang:latest AS builder
WORKDIR /app
COPY pkg/ pkg/
COPY notification-service/ notification-service/
WORKDIR /app/notification-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/service ./cmd/server

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/service .
EXPOSE 8040
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8040/api/health || exit 1
ENTRYPOINT ["./service"]
