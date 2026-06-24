FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata && \
    adduser -D -u 1001 -s /sbin/nologin appuser

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o bizpapertrail \
    .
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

COPY --from=builder /app/bizpapertrail /bizpapertrail

USER appuser

EXPOSE 8080

ENTRYPOINT ["/bizpapertrail"]