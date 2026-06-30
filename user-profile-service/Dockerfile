FROM golang:latest AS builder
WORKDIR /app
COPY pkg/ pkg/
COPY user-profile-service/ user-profile-service/
WORKDIR /app/user-profile-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/service ./cmd/server

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/service .
EXPOSE 8020
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8020/api/health || exit 1
ENTRYPOINT ["./service"]
