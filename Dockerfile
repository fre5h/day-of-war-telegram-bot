FROM golang:1.27.5-alpine AS builder
RUN mkdir /build
RUN mkdir /build/internal
ADD go.mod go.sum cmd/main.go /build/
ADD internal/ /build/internal/
WORKDIR /build
RUN go build -o day-of-war-telegram-bot

FROM alpine
RUN adduser -S -D -H -h /app appuser
USER appuser
COPY --from=builder /build/day-of-war-telegram-bot /app/
WORKDIR /app
CMD ["./day-of-war-telegram-bot"]

