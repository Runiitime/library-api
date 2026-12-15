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

RUN apk add --no-cache postgresql-client

RUN adduser -D -u 10001 app

WORKDIR /app

COPY --from=builder /out/library-api ./library-api

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

USER app

EXPOSE 9091

ENTRYPOINT ["/entrypoint.sh"]

CMD ["./library-api"]