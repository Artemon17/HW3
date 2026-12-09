FROM golang:1.26.8-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o service .

FROM alpine:3.22

WORKDIR /app

RUN addgroup -S app && adduser -S app -G app \
    && mkdir -p data/artifacts data/metadata \
    && chown -R app:app /app

COPY --from=builder --chown=app:app /app/service ./service

USER app

EXPOSE 8081

CMD ["./service"]
