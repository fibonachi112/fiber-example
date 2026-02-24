package repositories

import (
	"database/sql"
	"errors"
	"fiberExample/internal/entities"
	"strings"
	"time"
)

type MysqlBooksRepository struct {
	db *sql.DB
}

func (b *MysqlBooksRepository) CreateOne(entity *entities.BookEntity) error {
	if entity == nil {
		return BooksRepositoryEntityNotSet
	}
	title := strings.TrimSpace(entity.Title)
	if title == "" {
		return BooksRepositoryTitleIsEmpty
	}

	createdAt := time.Now().UTC()

	res, err := b.db.Exec("insert into books (title, created_at) values (?, ?)", title, createdAt)
	if err != nil {
		return errors.Join(BooksRepositoryCreateOneError, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	entity.Id = func(id int) *int { return &id }(int(id))
	entity.CreatedAt = &createdAt
	return nil
}

func NewMysqlBooksRepository(db *sql.DB) *MysqlBooksRepository {
	return &MysqlBooksRepository{db: db}
}
