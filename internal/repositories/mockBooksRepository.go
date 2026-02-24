package repositories

import (
	"errors"
	"fiberExample/internal/entities"
	"github.com/go-sql-driver/mysql"
	"math/rand"
	"time"
)

const FLOW_TYPE_CREATE_ONE_SUCCESS = 1
const FLOW_TYPE_CREATE_ONE_ERROR = 2
const FLOW_TYPE_FIND_ONE_ERROR = 3

type bookStore struct {
	FlowTypeCode int
	s            map[int]*entities.BookEntity
}

func (b *bookStore) FindOne(id int) (*entities.BookEntity, error) {
	if b.FlowTypeCode == FLOW_TYPE_FIND_ONE_ERROR {
		return nil, BooksRepositoryFindOneError
	}
	if entity, ok := b.s[id]; ok {
		return entity, nil
	} else {
		return nil, BooksRepositoryNotFoundError
	}
}

func ptr[T any](a T) *T {
	return &a
}

func (b *bookStore) CreateOne(entity *entities.BookEntity) error {
	switch b.FlowTypeCode {
	case FLOW_TYPE_CREATE_ONE_ERROR:
		return errors.Join(BooksRepositoryCreateOneError, &mysql.MySQLError{
			Number:   0,
			SQLState: [5]byte{},
			Message:  "create one state error",
		})
	default:
		entity.Id = ptr(rand.Intn(1000))
		entity.CreatedAt = ptr(time.Now())
		b.s[*entity.Id] = entity
		return nil
	}
}

type MockBookRepository struct {
	FlowTypeCode int
	Store        *bookStore
}

func (m *MockBookRepository) CreateOne(entity *entities.BookEntity) error {
	return m.Store.CreateOne(entity)
}

func NewMockBookRepository(flowTypeCode int) *MockBookRepository {
	return &MockBookRepository{flowTypeCode, &bookStore{flowTypeCode, make(map[int]*entities.BookEntity)}}
}
