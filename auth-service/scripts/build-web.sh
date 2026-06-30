#!/bin/bash
set -e

AUTH_SERVICE_DIR="$(cd "$(dirname "$0")/.." && pwd)"
WEB_DIR="$AUTH_SERVICE_DIR/../auth-web"
TARGET_DIR="$AUTH_SERVICE_DIR/cmd/server/web/dist"

echo "Building frontend..."
cd "$WEB_DIR"
npm run build

echo "Copying dist to auth-service/cmd/server/web/dist..."
rm -rf "$TARGET_DIR"
mkdir -p "$AUTH_SERVICE_DIR/cmd/server/web"
cp -r "$WEB_DIR/dist" "$TARGET_DIR"

echo "Done. Frontend embedded at $TARGET_DIR"
