package handlers

import (
	"fiberExample/internal/entities"
	"fiberExample/internal/pkg/logger"
	"fiberExample/internal/pkg/validation"
	"fiberExample/internal/services/books/createOne"
	"fiberExample/internal/transport/http/requests"
	"fiberExample/internal/transport/http/responces"
	"github.com/gofiber/fiber/v3"
)

func PingHandler(c fiber.Ctx) error {
	return c.Status(200).JSON(map[string]any{
		"message": "pong",
		"status":  200,
	})
}

type BooksHandler struct {
	l logger.ILogger
	u createOne.ICreateNewBookUseCase
}

func (h *BooksHandler) BooksCreateOneHandler(c fiber.Ctx) error {
	// достаем bodyEntity из контекста

	BookRequest := validation.Body[requests.BookCreateOneRequest](c)

	e := &entities.BookEntity{Title: BookRequest.Title}

	err := h.u.Run(e)
	if err != nil {
		return err
	}
	resp := responces.BooksCreateOneResponse{
		Id:        *e.Id,
		Title:     e.Title,
		CreatedAt: e.CreatedAt.String(),
	}
	return c.Status(200).JSON(resp)
}

func NewBooksHandler(iLogger logger.ILogger, useCase createOne.ICreateNewBookUseCase) *BooksHandler {
	return &BooksHandler{iLogger, useCase}
}
