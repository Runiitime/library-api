package storage

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Postgres struct {
	conn *pgx.Conn
	ctx  context.Context
}

func NewPostgres(ctx context.Context) *Postgres {
	return &Postgres{conn: nil, ctx: ctx}
}

func (p *Postgres) CreateConnection(connStr string) error {
	conn, err := pgx.Connect(p.ctx, connStr)
	p.conn = conn

	return err
}

func (p *Postgres) CloseConnection() error {
	return p.conn.Close(p.ctx)
}
