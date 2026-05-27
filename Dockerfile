FROM golang:1.26.2-alpine AS builder
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o tasker-api .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata sqlite rclone
WORKDIR /app
COPY --from=builder /app/tasker-api .
COPY entrypoint.sh .
EXPOSE 8080
CMD ["./entrypoint.sh"]    