FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/sample-app main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/sample-app .
CMD ["./sample-app"]
