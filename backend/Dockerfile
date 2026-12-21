FROM golang:1.27.5-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /api ./cmd/api

FROM alpine:3.22

# Go's time.LoadLocation reads the IANA timezone database from the OS image.
RUN apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/Europe/Moscow /etc/localtime \
    && echo "Europe/Moscow" > /etc/timezone

ENV TZ=Europe/Moscow

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=builder /api /app/api

USER app

EXPOSE 8080

ENTRYPOINT ["/app/api"]