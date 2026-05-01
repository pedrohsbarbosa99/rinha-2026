FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN go build -o /app/api ./cmd/api

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/api ./api
COPY resources ./resources

EXPOSE 3000

CMD ["./api"]
