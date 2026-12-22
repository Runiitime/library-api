package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"library-api/models"
	"library-api/storage"
	bookMSG "library-api/storage/msg"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/invopop/validation"
	"github.com/invopop/validation/is"
	"github.com/jackc/pgx/v5/pgtype"
)

type BookQuerier interface {
	CreateBook(ctx context.Context, book models.Book) (int, error)
	DeleteBook(ctx context.Context, id int) error
	SelectBooksByID(ctx context.Context, ids []int) ([]models.Book, error)
	UpdateBookStatus(ctx context.Context, id int, completed bool) error
	FilterBooks(ctx context.Context, filter storage.Filter) ([]models.Book, error)
}

type HTTPHandlers struct {
	queries BookQuerier
}

func NewHTTPHandlers(queries *storage.BookQuery) *HTTPHandlers {
	return &HTTPHandlers{
		queries: queries,
	}
}

// HandleCreateBook Create book
//
//	@Summary      Create a book
//	@Description  create a book
//	@Tags		  book
//	@Accept       json
//	@Produce      json
//	@Param		  book	body	 models.Book	true	"book info"
//	@Success      201  {object}  models.Book
//	@Failure      400  {object}  models.ErrorDTO
//	@Failure      500  {object}  models.ErrorDTO
//	@Router       /books [post]
func (h *HTTPHandlers) HandleCreateBook(w http.ResponseWriter, r *http.Request) {
	var data models.Book

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&data); err != nil {
		h.handleDoError(err, w, http.StatusBadRequest)
		return
	}

	id, err := h.queries.CreateBook(r.Context(), data)
	if err != nil {
		if errors.Is(err, bookMSG.ErrValidation) {
			h.handleDoError(err, w, http.StatusBadRequest)
			return
		}

		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}

	data.ID = id

	log.Println(bookMSG.BookWasCreated)

	b, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}
}

// HandleDeleteBook Delete book
//
//	@Summary      Delete a book
//	@Description  delete a book by id
//	@Tags		  book
//	@Param		  id	path	 int	true	"book ID"	Format(int)
//	@Success      204  {}  No content
//	@Failure      400  {object}  models.ErrorDTO
//	@Failure      404  {object}  models.ErrorDTO
//	@Failure      500  {object}  models.ErrorDTO
//	@Router       /books/{id}    [delete]
func (h *HTTPHandlers) HandleDeleteBook(w http.ResponseWriter, r *http.Request) {
	id, _ := mux.Vars(r)["id"]
	bookID, err := strconv.Atoi(id)
	if err != nil {
		h.handleDoError(err, w, http.StatusBadRequest)
		return
	}

	if err := h.queries.DeleteBook(r.Context(), bookID); err != nil {
		if errors.Is(err, bookMSG.ErrBookNotFound) {
			h.handleDoError(bookMSG.ErrBookNotFound, w, http.StatusNotFound)
			return
		}
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleGetBookByID Get book by id
//
//		@Summary      Get a book by id
//		@Description  get a book by id
//		@Tags		  book
//		@Produce      json
//	 	@Param 		  id path int true "book ID"	Format(int)
//		@Success      200  {object}  models.Book
//		@Failure      400  {object}  models.ErrorDTO
//		@Failure      404  {object}  models.ErrorDTO
//		@Failure      500  {object}  models.ErrorDTO
//		@Router       /books/{id} [get]
func (h *HTTPHandlers) HandleGetBookByID(w http.ResponseWriter, r *http.Request) {
	id, _ := mux.Vars(r)["id"]

	n, err := strconv.Atoi(id)
	if err != nil {
		h.handleDoError(bookMSG.ErrBookNotFound, w, http.StatusBadRequest)
		return
	}

	books, err := h.queries.SelectBooksByID(r.Context(), []int{n})
	if err != nil {
		h.handleDoError(err, w)
		return
	}

	if len(books) == 0 {
		h.handleDoError(bookMSG.ErrBookNotFound, w, http.StatusNotFound)
		return
	}

	b, err := json.MarshalIndent(books[0], "", "    ")
	if err != nil {
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(b); err != nil {
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}
}

// HandleChangeCompletedStatus Change book status "completed"
//
//	@Summary      Change a book status "completed"
//	@Description  change a book status "completed"
//	@Tags		  book
//	@Accept       json
//	@Param 		  id path int true "Book ID"	Format(int)
//	@Param 		  completed body  models.BookStatusDTO true "completed value"
//	@Success      204  {}       No content
//	@Failure      400  {object}  models.ErrorDTO
//	@Failure      404  {object}  models.ErrorDTO
//	@Failure      500  {object}  models.ErrorDTO
//	@Router       /books/{id} [patch]
func (h *HTTPHandlers) HandleChangeCompletedStatus(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	decoder := json.NewDecoder(r.Body)

	var status models.BookStatusDTO
	if err := decoder.Decode(&status); err != nil {
		h.handleDoError(err, w, http.StatusBadRequest)
		return
	}

	n, err := strconv.Atoi(id)
	if err != nil {
		h.handleDoError(err, w)
		return
	}

	if err := h.queries.UpdateBookStatus(r.Context(), n, status.Completed); err != nil {
		if errors.Is(err, bookMSG.ErrBookNotFound) {
			h.handleDoError(bookMSG.ErrBookNotFound, w, http.StatusNotFound)
			return
		}
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAllBooks Get all books
//
//	@Summary      Get all books
//	@Description  get all books, optionally filtered by status or author
//	@Tags		  books
//	@Produce      json
//	@Param 		  completed query string    false "string valid"
//	@Param		  author query	  string	false	"Search books by author"
//	@Success      200  {array}   []models.Book
//	@Failure      400  {object}  models.ErrorDTO
//	@Failure      500  {object}  models.ErrorDTO
//	@Router       /books [get]
func (h *HTTPHandlers) HandleGetAllBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	var completedParam pgtype.Bool
	var authorParam pgtype.Text

	if val := query.Get("completed"); val != "" {
		b, e := strconv.ParseBool(val)
		if e != nil {
			h.handleDoError(bookMSG.ErrWrongQueryParamValue, w, http.StatusBadRequest)
			return
		}
		completedParam = pgtype.Bool{Valid: true, Bool: b}
	}

	if val := query.Get("author"); val != "" {
		e := validation.Validate(val, validation.Required, validation.Length(3, 50), is.UTFLetter)
		if e != nil {
			h.handleDoError(bookMSG.ErrWrongQueryParamValue, w, http.StatusBadRequest)
			return
		}
		authorParam = pgtype.Text{Valid: true, String: val}
	}

	var books []models.Book
	var err error

	books, err = h.queries.FilterBooks(r.Context(), storage.Filter{
		Completed: completedParam,
		Author:    authorParam,
	})

	if err != nil {
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}

	b, err := json.MarshalIndent(books, "", "    ")
	if err != nil {
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(b); err != nil {
		h.handleDoError(err, w, http.StatusInternalServerError)
		return
	}
}

/*
	handleDoError

Params:
  - error
  - http.ResponseWriter
  - (optional) status []int (by default = http.StatusBadRequest)

Log error and sent http.Error with error message and error status
*/
func (h *HTTPHandlers) handleDoError(e error, w http.ResponseWriter, status ...int) {
	httpStatus := http.StatusBadRequest
	if len(status) > 0 {
		httpStatus = status[0]
	}

	errDTO := models.ErrorDTO{Message: e.Error()}
	log.Println(errDTO)
	http.Error(w, errDTO.String(), httpStatus)
}
