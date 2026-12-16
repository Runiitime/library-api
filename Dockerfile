# ---------- build ----------
FROM golang:1.26.4-alpine AS builder

WORKDIR /code

RUN apk add --no-cache git

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.1

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /out/library-api .

# ---------- runtime ----------
FROM alpine:3.20

RUN apk add --no-cache postgresql-client ca-certificates

RUN adduser -D -u 10001 app

WORKDIR /app

COPY --from=builder /out/library-api ./library-api
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
COPY db/migrations /app/migrations

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

USER app

EXPOSE 9091

ENTRYPOINT ["/entrypoint.sh"]

CMD ["./library-api"]