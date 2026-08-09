FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o kong-rmq-service main.go

FROM alpine:3.20 AS runtime
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/kong-rmq-service .
COPY --from=builder /app/config ./config
EXPOSE 8080
ENTRYPOINT ["./kong-rmq-service"]
