package repositories

import "fiberExample/internal/entities"

type IBooksRepository interface {
	CreateOne(entity *entities.BookEntity) error
}
