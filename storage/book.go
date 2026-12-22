package storage

import (
	"context"
	"fmt"
	"library-api/models"
	"library-api/storage/helpers"
	bookMSG "library-api/storage/msg"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type BookQuery struct {
	storage *Postgres
}

type Filter struct {
	Completed pgtype.Bool
	Author    pgtype.Text
}

func NewBookQuery(storage *Postgres) *BookQuery {
	return &BookQuery{
		storage: storage,
	}
}

func (b *BookQuery) CreateBook(ctx context.Context, book models.Book) (int, error) {
	if err := helpers.ValidateBook(book); err != nil {
		return -1, fmt.Errorf("%w: %w", bookMSG.ErrValidation, err)
	}

	var id int
	q := `
	INSERT INTO library
	(title, review, author, published, pages, completed, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id;`

	err := b.storage.conn.QueryRow(
		ctx,
		q,
		book.Title,
		book.Review,
		book.Author,
		book.PublishedYear,
		book.Pages,
		false,
		time.Now()).Scan(&id)

	if err != nil {
		log.Println(bookMSG.ErrQueryRow, err)
		return -1, err
	}

	return id, nil
}

func (b *BookQuery) DeleteBook(ctx context.Context, bookID int) error {
	q := `
	DELETE FROM library
	WHERE id=$1
	`
	tag, err := b.storage.conn.Exec(ctx, q, bookID)
	if err != nil {
		log.Println(bookMSG.ErrExec, err)
		return err
	}

	if tag.RowsAffected() == 0 {
		return bookMSG.ErrBookNotFound
	}

	return nil
}

func (b *BookQuery) SelectBooksByID(ctx context.Context, ids []int) ([]models.Book, error) {
	q := `
	SELECT id, title, review, published, author, pages, completed, created_at, completed_at FROM library
	WHERE id = ANY($1)
	ORDER BY id ASC`

	rows, err := b.storage.conn.Query(ctx, q, ids)
	if err != nil {
		log.Println(bookMSG.ErrQuery, err)
		return nil, err
	}

	defer rows.Close()

	return helpers.ConvertRows(rows)
}

func (b *BookQuery) FilterBooks(ctx context.Context, args Filter) ([]models.Book, error) {
	q := `
	SELECT id, title, review, published, author, pages, completed, created_at, completed_at FROM library
 	WHERE ($1::boolean IS NULL OR completed = $1)
	AND ($2::text IS NULL OR author = $2)
	ORDER BY id`

	rows, err := b.storage.conn.Query(ctx, q, args.Completed, args.Author)
	if err != nil {
		log.Println(bookMSG.ErrQuery, err)
		return nil, err
	}

	defer rows.Close()
	return helpers.ConvertRows(rows)
}

func (b *BookQuery) UpdateBookStatus(ctx context.Context, id int, isCompleted bool) error {
	q := `
	UPDATE library
	SET completed=$1, completed_at=$2
	WHERE id = $3`

	var conpletedAt time.Time

	if isCompleted {
		conpletedAt = time.Now()
	}

	tag, err := b.storage.conn.Exec(
		ctx,
		q,
		isCompleted,
		conpletedAt,
		id,
	)

	if err != nil {
		log.Println(bookMSG.ErrExec, err)
		return err
	}

	if tag.RowsAffected() == 0 {
		return bookMSG.ErrBookNotFound
	}

	return nil
}
