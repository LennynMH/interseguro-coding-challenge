FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /api-go ./cmd/api

FROM alpine:3.20

WORKDIR /app
RUN adduser -D -g '' appuser
USER appuser

COPY --from=builder /api-go .

ENV PORT=3000
EXPOSE 3000

CMD ["./api-go"]
