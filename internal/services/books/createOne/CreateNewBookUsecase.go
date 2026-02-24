package createOne

import (
	"errors"
	"fiberExample/internal/entities"
	"fiberExample/internal/pkg/logger"
	"fiberExample/internal/pkg/metrics"
	"fiberExample/internal/repositories"
	"fmt"
	"time"
)

type BooksCreateNewBookUseCase struct {
	r repositories.IBooksRepository
	l logger.ILogger
	m metrics.IMetrics
}

// регистрируем новую книгу в базе
func (b *BooksCreateNewBookUseCase) Run(entity *entities.BookEntity) error {
	// замеряем время выполнения запроса
	b.l.Info("start create new book with title: " + entity.Title)

	timeStart := time.Now()
	defer func() {
		b.m.Dur(METRICS_CREATE_ONE_DUR, time.Since(timeStart).Seconds(), nil)
	}()

	// создаем запись в базе
	err := b.r.CreateOne(entity)
	if err != nil {
		b.HandleRepoCreateError(err)
		return errors.Join(CreateOneDbError, err)
	}

	b.OnSuccess(entity)
	return nil
}

// HandleRepoCreateError обработка ошибки при создании записи в репозитории
func (b *BooksCreateNewBookUseCase) HandleRepoCreateError(err error) {
	// при ошибке отправляем метрику общих ошибок
	b.m.Inc(METRICS_CREATE_ONE_ERROR_INC, nil)
	if errors.Is(err, repositories.BooksRepositoryCreateOneError) {
		// если ошибка в базе отправляем метрику
		b.m.Inc(METRICS_CREATE_ONE_DB_ERROR_INC, nil)
	}
	b.l.Error("error occured while create user with repository", err)
}

// OnSuccess отрпавка лог и метрик в случае успеха
func (b *BooksCreateNewBookUseCase) OnSuccess(entity *entities.BookEntity) {
	// при успехе тоже отправляем метрики и логируем
	b.l.Info(fmt.Sprintf("book with title: %s and id %d created", entity.Title, entity.Id))
	b.m.Inc(METRICS_CREATE_ONE_INC, nil)
}

// создаем новый юзкейс
func New(repo repositories.IBooksRepository, logger logger.ILogger, metrics metrics.IMetrics) ICreateNewBookUseCase {
	return &BooksCreateNewBookUseCase{repo, logger, metrics}
}
