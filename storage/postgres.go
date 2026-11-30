package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func CreateConnection(ctx context.Context, connStr string) (*pgx.Conn, error) {
	return pgx.Connect(ctx, connStr)
}

func CloseConnection(ctx context.Context, conn *pgx.Conn) {
	if err := conn.Close(ctx); err != nil {
		if errors.Is(err, context.Canceled) {

		}
	}
}
