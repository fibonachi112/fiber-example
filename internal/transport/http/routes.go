package http

import (
	"fiberExample/internal/pkg/validation"
	"fiberExample/internal/serviceContainer"
	"fiberExample/internal/transport/http/handlers"
	"fiberExample/internal/transport/http/requests"
	"github.com/gofiber/fiber/v3"
)

func ApplyRoutes(app *fiber.App, sc serviceContainer.IServiceContainer) {
	app.Get("/ping", handlers.PingHandler)

	booksHandler := handlers.NewBooksHandler(sc.GetLogger(), sc.GetCreateBookUseCase())

	app.Post("/books/createOne", validation.ValidateBodyRequest[requests.BookCreateOneRequest](sc), booksHandler.BooksCreateOneHandler)
}
