FROM golang:latest AS builder
WORKDIR /app
COPY pkg/ pkg/
COPY api-gateway/ api-gateway/
COPY docs/ docs/
WORKDIR /app/api-gateway
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/service ./cmd/server

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/service .
COPY --from=builder /app/docs docs/
COPY --from=builder /app/api-gateway/swagger.html .
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/health || exit 1
ENTRYPOINT ["./service"]
