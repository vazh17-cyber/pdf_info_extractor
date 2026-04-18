# Stage 1: Build
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod init pdf-orchestrator && go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Stage 2: Final
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/main .
CMD ["./main"]