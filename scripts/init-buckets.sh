#!/usr/bin/env sh
set -e

echo "Waiting for RustFS..."
until aws --endpoint-url="${RUSTFS_ENDPOINT}" s3 ls >/dev/null 2>&1; do
  sleep 2
done

echo "Creating buckets..."
aws --endpoint-url="${RUSTFS_ENDPOINT}" s3 mb "s3://${MEDIA_UPLOADS_BUCKET}" || true
aws --endpoint-url="${RUSTFS_ENDPOINT}" s3 mb "s3://${MEDIA_TRANSCODED_BUCKET}" || true

echo "Bucket initialization complete."
