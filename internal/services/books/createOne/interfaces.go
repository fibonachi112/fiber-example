package createOne

import "fiberExample/internal/entities"

type ICreateNewBookUseCase interface {
	Run(entity *entities.BookEntity) error
}
