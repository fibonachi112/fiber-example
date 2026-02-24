package createOne

import "errors"

var (
	CreateOneDbError  = errors.New("create one book db error")
	BookNotFoundError = errors.New("book not found")
)
