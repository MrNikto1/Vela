#!/bin/bash
set -euo pipefail

REGISTRY="${1:-vela}"
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
BUILD_DIR="/tmp/vela-build"
mkdir -p "$BUILD_DIR"

SERVICES=(
  "auth:auth-service:./cmd/server"
  "chat:chat-service:./cmd/api"
  "voice-video:voice-video-service:./cmd/server"
  "config:config-service:./cmd/server"
  "analytics:analytics-service:./cmd/server"
  "notification:notification-service:./cmd/server"
  "user-profile:user-profile-service:./cmd/server"
  "api-gateway:api-gateway:./cmd/server"
)

for entry in "${SERVICES[@]}"; do
  NAME="${entry%%:*}"
  rest="${entry#*:}"
  DIR="${rest%%:*}"
  CMD="${rest##*:}"
  IMAGE="${REGISTRY}/${NAME}:latest"

  echo ">>> Building ${NAME} binary..."
  cd "${ROOT}/${DIR}"
  CGO_ENABLED=0 go build -ldflags="-s -w" -o "${BUILD_DIR}/${NAME}" "${CMD}"

  echo ">>> Building ${IMAGE}..."
  cat > "${BUILD_DIR}/Dockerfile.${NAME}" << DOCKERFILE
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY ${NAME} /app/${NAME}
EXPOSE 8080
CMD ["/app/${NAME}"]
DOCKERFILE

  docker build -t "${IMAGE}" -f "${BUILD_DIR}/Dockerfile.${NAME}" "${BUILD_DIR}"

  if [ "${REGISTRY}" != "vela" ]; then
    echo ">>> Pushing ${IMAGE}..."
    docker push "${IMAGE}"
  fi
done

echo ">>> Done! To deploy:"
echo "    kubectl apply -k deploy/k8s/"
