FROM golang:1.24.1-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/shortener ./cmd/shortener

FROM alpine:3.21

WORKDIR /app
RUN adduser -D -g '' appuser

COPY --from=builder /out/shortener /app/shortener
COPY config /app/config
COPY migrations /app/migrations

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/shortener"]
CMD ["-storage=memory"]
