package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"library-api/models"
	"library-api/storage"
	"library-api/storage/helpers"
	bookMSG "library-api/storage/msg"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- Мок хранилища ----------
type mockBookQuerier struct {
	createBookFn       func(ctx context.Context, book models.Book) (int, error)
	deleteBookFn       func(ctx context.Context, id int) error
	selectBooksByIDFn  func(ctx context.Context, ids []int) ([]models.Book, error)
	updateBookStatusFn func(ctx context.Context, id int, completed bool) error
	filterBooksFn      func(ctx context.Context, filter storage.Filter) ([]models.Book, error)
}

func (m *mockBookQuerier) CreateBook(ctx context.Context, book models.Book) (int, error) {
	return m.createBookFn(ctx, book)
}

func (m *mockBookQuerier) DeleteBook(ctx context.Context, id int) error {
	return m.deleteBookFn(ctx, id)
}

func (m *mockBookQuerier) SelectBooksByID(ctx context.Context, ids []int) ([]models.Book, error) {
	return m.selectBooksByIDFn(ctx, ids)
}

func (m *mockBookQuerier) UpdateBookStatus(ctx context.Context, id int, completed bool) error {
	return m.updateBookStatusFn(ctx, id, completed)
}

func (m *mockBookQuerier) FilterBooks(ctx context.Context, filter storage.Filter) ([]models.Book, error) {
	return m.filterBooksFn(ctx, filter)
}

// ---------- Вспомогательные функции ----------
func newTestHandler(mock *mockBookQuerier) *HTTPHandlers {
	return &HTTPHandlers{queries: mock}
}

func setURLVars(r *http.Request, vars map[string]string) *http.Request {
	return mux.SetURLVars(r, vars)
}

// ---------- HandleCreateBook ----------
func TestHandleCreateBook_Success(t *testing.T) {
	mock := &mockBookQuerier{
		createBookFn: func(ctx context.Context, book models.Book) (int, error) {
			return 42, nil
		},
	}
	h := newTestHandler(mock)

	book := models.Book{
		ID:            42,
		Author:        "Кевин Джей Андерсон",
		Pages:         384,
		PublishedYear: "2026",
		Review:        "",
		Title:         "Над бездной",
	}

	helpers.ValidateBook(book)

	jsonBody, _ := json.Marshal(book)
	req := httptest.NewRequest(http.MethodPost, "/books", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	h.HandleCreateBook(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp models.Book
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, book, resp)
}

func TestHandleCreateBook_DecodeError(t *testing.T) {
	mock := &mockBookQuerier{}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodPost, "/books", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	h.HandleCreateBook(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleCreateBook_StorageError(t *testing.T) {
	mock := &mockBookQuerier{
		createBookFn: func(ctx context.Context, book models.Book) (int, error) {
			return -1, errors.New("db error")
		},
	}
	h := newTestHandler(mock)

	body := models.Book{Title: "Test"}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/books", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	h.HandleCreateBook(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestHandleCreateBook_ValidationError(t *testing.T) {
	mock := &mockBookQuerier{
		createBookFn: func(ctx context.Context, book models.Book) (int, error) {
			return -1, bookMSG.ErrValidation
		},
	}
	h := newTestHandler(mock)

	err := helpers.ValidateBook(models.Book{})

	jsonBody, _ := json.Marshal(err)
	req := httptest.NewRequest(http.MethodPost, "/books", bytes.NewReader(jsonBody))
	w := httptest.NewRecorder()

	h.HandleCreateBook(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// ---------- HandleDeleteBook ----------
func TestHandleDeleteBook_Success(t *testing.T) {
	mock := &mockBookQuerier{
		deleteBookFn: func(ctx context.Context, id int) error {
			return nil
		},
	}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodDelete, "/books/1", nil)
	req = setURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	h.HandleDeleteBook(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestHandleDeleteBook_InvalidID(t *testing.T) {
	mock := &mockBookQuerier{}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodDelete, "/books/abc", nil)
	req = setURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()

	h.HandleDeleteBook(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleDeleteBook_NotFound(t *testing.T) {
	mock := &mockBookQuerier{
		deleteBookFn: func(ctx context.Context, id int) error {
			return bookMSG.ErrBookNotFound
		},
	}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodDelete, "/books/999", nil)
	req = setURLVars(req, map[string]string{"id": "999"})
	w := httptest.NewRecorder()

	h.HandleDeleteBook(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ---------- HandleGetBookByID ----------
func TestHandleGetBookByID_Success(t *testing.T) {
	mock := &mockBookQuerier{
		selectBooksByIDFn: func(ctx context.Context, ids []int) ([]models.Book, error) {
			return []models.Book{{ID: 1, Title: "Book One"}}, nil
		},
	}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/books/1", nil)
	req = setURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	h.HandleGetBookByID(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp models.Book
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.ID)
	assert.Equal(t, "Book One", resp.Title)
}

func TestHandleGetBookByID_NotFound(t *testing.T) {
	mock := &mockBookQuerier{
		selectBooksByIDFn: func(ctx context.Context, ids []int) ([]models.Book, error) {
			return []models.Book{}, nil
		},
	}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/books/999", nil)
	req = setURLVars(req, map[string]string{"id": "999"})
	w := httptest.NewRecorder()

	h.HandleGetBookByID(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ---------- HandleChangeCompletedStatus ----------
func TestHandleChangeCompletedStatus_Success(t *testing.T) {
	mock := &mockBookQuerier{
		updateBookStatusFn: func(ctx context.Context, id int, completed bool) error {
			return nil
		},
	}
	h := newTestHandler(mock)

	body := models.BookStatusDTO{Completed: true}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, "/books/1", bytes.NewReader(jsonBody))
	req = setURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()

	h.HandleChangeCompletedStatus(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestHandleChangeCompletedStatus_NotFound(t *testing.T) {
	mock := &mockBookQuerier{
		updateBookStatusFn: func(ctx context.Context, id int, completed bool) error {
			return bookMSG.ErrBookNotFound
		},
	}
	h := newTestHandler(mock)

	body := models.BookStatusDTO{Completed: true}
	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, "/books/999", bytes.NewReader(jsonBody))
	req = setURLVars(req, map[string]string{"id": "999"})
	w := httptest.NewRecorder()

	h.HandleChangeCompletedStatus(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// ---------- HandleGetAllBooks ----------
func TestHandleGetAllBooks_NoFilters(t *testing.T) {
	mock := &mockBookQuerier{
		filterBooksFn: func(ctx context.Context, filter storage.Filter) ([]models.Book, error) {
			return []models.Book{{ID: 1, Title: "Book"}}, nil
		},
	}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/books", nil)
	w := httptest.NewRecorder()

	h.HandleGetAllBooks(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp []models.Book
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp, 1)
}

func TestHandleGetAllBooks_CompletedFilter(t *testing.T) {
	var capturedFilter storage.Filter
	mock := &mockBookQuerier{
		filterBooksFn: func(ctx context.Context, filter storage.Filter) ([]models.Book, error) {
			capturedFilter = filter
			return []models.Book{}, nil
		},
	}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/books?completed=true", nil)
	w := httptest.NewRecorder()

	h.HandleGetAllBooks(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, capturedFilter.Completed.Valid)
	assert.True(t, capturedFilter.Completed.Bool)
}

func TestHandleGetAllBooks_InvalidCompleted(t *testing.T) {
	mock := &mockBookQuerier{}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/books?completed=notbool", nil)
	w := httptest.NewRecorder()

	h.HandleGetAllBooks(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleGetAllBooks_AuthorFilterValid(t *testing.T) {
	var capturedFilter storage.Filter
	mock := &mockBookQuerier{
		filterBooksFn: func(ctx context.Context, filter storage.Filter) ([]models.Book, error) {
			capturedFilter = filter
			return []models.Book{}, nil
		},
	}
	h := newTestHandler(mock)

	req := httptest.NewRequest(http.MethodGet, "/books?author=TestAuthor", nil)
	w := httptest.NewRecorder()

	h.HandleGetAllBooks(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, capturedFilter.Author.Valid)
	assert.Equal(t, "TestAuthor", capturedFilter.Author.String)
}

func TestHandleGetAllBooks_AuthorFilterInvalid(t *testing.T) {
	mock := &mockBookQuerier{}
	h := newTestHandler(mock)

	// Слишком короткое имя (валидация Length(3,50))
	req := httptest.NewRequest(http.MethodGet, "/books?author=ab", nil)
	w := httptest.NewRecorder()

	h.HandleGetAllBooks(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
