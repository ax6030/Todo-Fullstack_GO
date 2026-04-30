FROM golang:1.22-alpine AS builder
WORKDIR /app

# Build context is Go_Space/ — corporate-ca.crt lives there and is NOT in git
COPY corporate-ca.crt /usr/local/share/ca-certificates/corporate-ca.crt
RUN apk add --no-cache ca-certificates && update-ca-certificates

COPY Todo-Fullstack_GO/backend/go.mod ./
RUN GONOSUMDB='*' go mod download
COPY Todo-Fullstack_GO/backend/ .
RUN CGO_ENABLED=0 GOOS=linux GONOSUMDB='*' go build -mod=mod -o server ./cmd/server

FROM alpine:3.19
# Copy CA bundle from builder (tzdata is embedded in binary via time/tzdata import)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /root/
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]
