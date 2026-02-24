package validation

import (
	"fiberExample/internal/serviceContainer"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

const LocalsBodyKey = "validatedBody"
const LocalsQueryKey = "validatedQuery"

var V = func() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	return v
}()

type fieldErr struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Param   string `json:"param,omitempty"`
}

func ValidateBodyRequest[T any](sc serviceContainer.IServiceContainer) fiber.Handler {
	return func(c fiber.Ctx) error {
		var dto T
		if err := c.Bind().Body(&dto); err != nil {
			sc.GetLogger().Error("error while parsing body request: ", err)
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "bad request",
				"error":   err.Error(),
			})
		}

		if err := V.Struct(&dto); err != nil {
			if verrs, ok := err.(validator.ValidationErrors); ok {
				out := make([]fieldErr, 0, len(verrs))
				for _, fe := range verrs {
					out = append(out, fieldErr{
						Field:   fe.Field(),
						Message: fe.Param(),
						Param:   fe.Tag(),
					})
				}
				sc.GetLogger().Error("validation error: ", verrs, out)
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"message": "bad request",
					"error":   out,
				})
			}
			sc.GetLogger().Error("validation error: ", err)

			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "bad request",
				"error":   err.Error(),
			})
		}
		c.Locals(LocalsBodyKey, &dto)
		return c.Next()
	}
}

func ValidateQueryRequest[T any](sc serviceContainer.IServiceContainer) fiber.Handler {
	return func(c fiber.Ctx) error {
		var dto T
		if err := c.Bind().Query(&dto); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "bad request",
				"error":   err.Error(),
			})
		}
		if err := V.Struct(&dto); err != nil {
			if verrs, ok := err.(validator.ValidationErrors); ok {
				out := make([]fieldErr, 0, len(verrs))
				for _, fe := range verrs {
					out = append(out, fieldErr{
						Field:   fe.Field(),
						Message: fe.Error(),
						Param:   fe.Tag(),
					})
				}

				sc.GetLogger().Error("validation error: ", verrs, out)
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"message": "bad request",
					"error":   out,
				})
			}
			sc.GetLogger().Error("validation error: ", err)

			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "bad request",
				"error":   err.Error(),
			})
		}
		c.Locals(LocalsQueryKey, &dto)
		return c.Next()
	}
}

func Body[T any](c fiber.Ctx) *T {
	v, _ := c.Locals(LocalsBodyKey).(*T)
	return v
}

func RequireUUIDParam(name string, sc serviceContainer.IServiceContainer) fiber.Handler {
	return func(c fiber.Ctx) error {
		id := c.Params(name)
		if _, err := uuid.Parse(id); err != nil {
			sc.GetLogger().Error("validation error: uuid param required", err, name)
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "bad request",
				"error":   "uuid " + name + " path param required",
			})
		}
		return c.Next()
	}
}

func RequireParam(name string, length int, sc serviceContainer.IServiceContainer) fiber.Handler {
	return func(c fiber.Ctx) error {
		id := c.Params(name, "")
		var valueLength = regexp.MustCompile(`^\d{` + strconv.Itoa(length) + `}$`)
		if !valueLength.MatchString(id) {

			sc.GetLogger().Error("validation error: param required", nil, map[string]any{
				"param_name":      name,
				"value":           id,
				"required_length": length,
			})
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":    "invalid " + name + " format",
				"expected": "20 digits",
				name:       id,
			})
		}
		return c.Next()
	}
}

func Query[T any](c fiber.Ctx) *T {
	v, _ := c.Locals(LocalsQueryKey).(*T)
	return v
}
