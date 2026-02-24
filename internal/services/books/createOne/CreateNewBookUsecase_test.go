package createOne

import (
	"fiberExample/internal/entities"
	logger2 "fiberExample/internal/pkg/logger"
	metrics2 "fiberExample/internal/pkg/metrics"
	"fiberExample/internal/repositories"
	"fmt"
	"testing"
)

func TestCreateNewBook(t *testing.T) {
	book := &entities.BookEntity{
		Title: "Как создавать тестируемый код на go",
	}

	t.Run("CreateNewBookSuccessCase", func(t *testing.T) {
		// создаем моки на ресурсы
		repo := repositories.NewMockBookRepository(repositories.FLOW_TYPE_CREATE_ONE_SUCCESS)
		logger := logger2.NewMockLogger()
		metrics := metrics2.NewMockMetrics()

		// создаем новый юзкейс
		useCase := New(repo, logger, metrics)

		// запускаем логику создания новой книги
		err := useCase.Run(book)

		if err != nil {
			t.Error(err)
		}
		// проверяем, если не присвоен id тест провален
		if book.Id == nil {
			t.Error("new book id is 0")
		}
		// проверяем, если не присвоена дата создания
		if book.CreatedAt == nil {
			t.Error("new book created at is nil")
		}

		//dump(t, book, logger, metrics)

	})

	t.Run("CreateNewBookErrorCase", func(t *testing.T) {
		book := &entities.BookEntity{
			Title: "Как создавать тестируемый код на go",
		}

		repo := repositories.NewMockBookRepository(repositories.FLOW_TYPE_CREATE_ONE_ERROR)
		logger := logger2.NewMockLogger()
		metrics := metrics2.NewMockMetrics()

		// создаем новый юзкейс
		useCase := New(repo, logger, metrics)

		// запускаем логику создания новой книги и ожидаем ошибку в базе
		err := useCase.Run(book)
		fmt.Println(err)
		if err == nil {
			t.Error("error is nil")
		}

		//dump(t, book, logger, metrics)
	})

	fmt.Println(book)
}

// dump - хелпер для вывода данных по результату тестов
func dump(t *testing.T, book *entities.BookEntity, logger *logger2.MockLogger, metrics *metrics2.MockMetrics) {
	t.Helper()
	// выводим данные
	fmt.Println("-----------------------")
	fmt.Printf("book: %+v\n", book)
	fmt.Println("-----------------------")
	fmt.Printf("inc metics %+v\n", metrics.IncMetrics)
	fmt.Println("-----------------------")
	fmt.Printf("dur metics %+v\n", metrics.DurMetrics)
	fmt.Println("-----------------------")
	fmt.Printf("logs %+v\n", logger)
	fmt.Println("-----------------------")
}
