package fiber

import (
	"context"
	"errors"
	"fiberExample/internal/serviceContainer"
	"fiberExample/internal/transport/http"
	"fmt"
	"github.com/gofiber/fiber/v3"
	recoverMiddleware "github.com/gofiber/fiber/v3/middleware/recover"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Cfg struct {
	AppName      string
	BodyLimit    int
	Concurrency  int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	ErrorHandler fiber.ErrorHandler
}

func NewCfgDefault() *Cfg {
	return &Cfg{
		AppName: "my-api",

		// Лимит тела запроса (по умолчанию 4MB) — лучше поставить под свой API. :contentReference[oaicite:0]{index=0}
		BodyLimit: 2 * 1024 * 1024, // 2MB

		// Ограничение одновременных соединений (дефолт очень высокий). :contentReference[oaicite:1]{index=1}
		Concurrency: 200_000,

		// Таймауты: по умолчанию Read/Write не ограничены (nil), лучше задать. :contentReference[oaicite:2]{index=2}
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,

		// Keep-alive idle: если 0 — берётся ReadTimeout; по умолчанию nil (без лимита). :contentReference[oaicite:3]{index=3}
		IdleTimeout:  60 * time.Second,
		ErrorHandler: ErrorHandler,
	}
}

func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
	}
	return c.Status(code).JSON(fiber.Map{
		"error": err.Error(),
	})
}

func StackTraceHandler(c fiber.Ctx, e any) {
	slog.Info("error", slog.Any("error", e))
}

func New(cfg *Cfg, sc serviceContainer.IServiceContainer) *fiber.App {

	if cfg == nil {
		cfg = NewCfgDefault()
	}

	app := fiber.New(fiber.Config{
		AppName:      cfg.AppName,
		BodyLimit:    cfg.BodyLimit,
		Concurrency:  cfg.Concurrency,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,

		ErrorHandler: cfg.ErrorHandler,
	})

	app.Use(recoverMiddleware.New(recoverMiddleware.Config{
		EnableStackTrace:  true,
		StackTraceHandler: StackTraceHandler,
	}))

	http.ApplyRoutes(app, sc)

	return app
}

func Listen(app *fiber.App, sc serviceContainer.IServiceContainer) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() { errCh <- app.Listen(fmt.Sprintf(":%s", sc.GetCfg().Fiber.Port)) }()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// В v3 есть Shutdown / ShutdownWithTimeout / ShutdownWithContext
	_ = app.ShutdownWithContext(shutdownCtx) // обработай ошибку как нужно
	_ = <-errCh
	log.Println("graceful stop")
	sc.CloseMysql()
}

func ListenContext(ctx context.Context, app *fiber.App, port int) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- app.Listen(fmt.Sprintf(":%d", port))
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = app.ShutdownWithContext(shutdownCtx)

		err := <-errCh
		log.Println("graceful stop")
		return err

	case err := <-errCh:
		// Сюда попадём, если Listen завершился сам (ошибка бинда порта и т.п.)
		return err
	}
}
