# backend/Dockerfile

# Stage 1: Build the Go binary
FROM golang:1.26-bookworm AS builder
WORKDIR /app

# Install the C-library required for packet sniffing
RUN apt-get update && apt-get install -y libpcap-dev

# Copy your Go files
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o network-radar-backend main.go

FROM debian:bookworm-slim
WORKDIR /app

RUN apt-get update && \
    apt-get install -y libpcap-dev && \
    rm -rf /var/lib/apt/lists/*
   


COPY --from=builder /app/network-radar-backend .

CMD ["./network-radar-backend"]