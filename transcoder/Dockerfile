# =========================
# Stage 1: build Go binary
# =========================
FROM golang:1.25-alpine AS go-builder

WORKDIR /app

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o transcoder ./cmd/transcoder


# =========================
# Stage 2: fetch static ffmpeg
# =========================
FROM alpine:3.19 AS ffmpeg

WORKDIR /ffmpeg

RUN apk add --no-cache curl tar xz

RUN curl -L \
    https://johnvansickle.com/ffmpeg/releases/ffmpeg-release-amd64-static.tar.xz \
    | tar -xJ --strip-components=1


# =========================
# Stage 3: runtime with bash
# =========================
FROM alpine:3.19

WORKDIR /app

# Runtime deps only
RUN apk add --no-cache \
    bash \
    ca-certificates \
    tzdata

# Go binary
COPY --from=go-builder /app/transcoder /app/transcoder

# FFmpeg binaries
COPY --from=ffmpeg /ffmpeg/ffmpeg /usr/local/bin/ffmpeg
COPY --from=ffmpeg /ffmpeg/ffprobe /usr/local/bin/ffprobe

ENTRYPOINT ["/app/transcoder"]
