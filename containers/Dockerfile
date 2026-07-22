FROM golang:1.25-alpine AS builder

WORKDIR /app

# COPY go.mod go.sum ./
COPY go.mod ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/porkbun-cli \
    ./cmd/porkbun-cli


FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/porkbun-cli /usr/local/bin/porkbun-cli

ENTRYPOINT ["porkbun-cli"]