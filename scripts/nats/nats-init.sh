#!/bin/sh
set -e

echo "========================================="
echo "NATS INITIALIZATION"
echo "========================================="

echo "Waiting for NATS... at $NATS_URL"
until nats --server "$NATS_URL" server check connection>/dev/null 2>&1; do
  sleep 1
done

echo "Creating JetStream stream (idempotent)..."

TRANSCODE_JOBS=TRANSCODE_JOBS
SUBJECTS="jobs.transcode.*"
STORAGE=file
RETENTION=limits
DISCARD=old
MAX_MSGS=-1
MAX_MSG_SIZE=-1
MAX_BYTES=-1
MAX_AGE=0
REPLICAS=1
MAX_MSGS_PER_SUBJECT=-1
DUPE_WINDOW="1m"

nats --server "$NATS_URL" stream add "$TRANSCODE_JOBS" \
  --subjects "$SUBJECTS" \
  --storage "$STORAGE" \
  --retention "$RETENTION" \
  --discard "$DISCARD" \
  --max-msgs="$MAX_MSGS" \
  --max-msg-size="$MAX_MSG_SIZE" \
  --max-bytes="$MAX_BYTES" \
  --max-age="$MAX_AGE" \
  --max-msgs-per-subject="$MAX_MSGS_PER_SUBJECT" \
  --dupe-window="$DUPE_WINDOW" \
  --replicas "$REPLICAS" \
  --no-allow-rollup \
  --deny-delete \
  --deny-purge

echo "Name:         $TRANSCODE_JOBS"
echo "Subjects:     $SUBJECTS"
echo "Storage:      $STORAGE"
echo "Retention:    $RETENTION"
echo "Discard:      $DISCARD"
echo "Max Messages: $MAX_MSGS"
echo "Max Bytes:    $MAX_BYTES"
echo "Max Age:      $MAX_AGE"
echo "Replicas:     $REPLICAS"


echo "JetStream initialization complete."
