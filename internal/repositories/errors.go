package repositories

import "errors"

var (
	BooksRepositoryFindOneError   = errors.New("error while find book by id")
	BooksRepositoryDbError        = errors.New("db error")
	BooksRepositoryEntityNotSet   = errors.New("entity not set")
	BooksRepositoryTitleIsEmpty   = errors.New("title is empty")
	BooksRepositoryNotFoundError  = errors.New("Book not found")
	BooksRepositoryCreateOneError = errors.New("Create book error")
)
