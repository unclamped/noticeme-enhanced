FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /noticeme ./cmd/noticeme

FROM alpine:latest
RUN apk add --no-cache ca-certificates curl && \
    addgroup -S noticeme && \
    adduser -S -G noticeme -H -s /sbin/nologin noticeme && \
    mkdir -p /etc/noticeme && \
    chown noticeme:noticeme /etc/noticeme
COPY --from=builder /noticeme /usr/local/bin/noticeme
USER noticeme
VOLUME ["/etc/noticeme"]
ENTRYPOINT ["/usr/local/bin/noticeme"]
CMD ["-config", "/etc/noticeme/config.toml"]
