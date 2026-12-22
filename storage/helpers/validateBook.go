package helpers

import (
	"library-api/models"

	"github.com/invopop/validation"
	"github.com/invopop/validation/is"
)

func ValidateBook(book models.Book) error {
	return validation.ValidateStruct(&book,
		validation.Field(&book.Title, validation.Required, validation.Length(3, 50), is.UTFLetter),
		validation.Field(&book.Author, validation.Required, validation.Length(3, 50), is.UTFLetter),
		validation.Field(&book.PublishedYear, validation.Required, validation.Length(4, 4), is.UTFNumeric),
		validation.Field(&book.Pages, validation.Required, validation.Length(2, 5), is.UTFNumeric),
		validation.Field(&book.Review, is.UTFLetter),
	)
}
