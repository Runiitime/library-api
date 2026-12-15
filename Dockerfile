# ---------- build ----------
FROM golang:1.26.4-alpine AS builder

WORKDIR /code

RUN apk add --no-cache git

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /out/library-api .

# ---------- runtime ----------
FROM alpine:3.20

RUN adduser -D -u 10001 app

USER app

WORKDIR /app

COPY --from=builder /out/library-api ./library-api

EXPOSE 9091

ENTRYPOINT ["./library-api"]