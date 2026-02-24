package tests

import (
	"encoding/json"
	"fiberExample/config"
	"fiberExample/internal/pkg/fiber"
	"fiberExample/internal/serviceContainer"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHttp(t *testing.T) {
	cfg := config.NewConfig("./../", "APP")
	cfg.App.Env = "test"
	sc := serviceContainer.New(cfg)
	app := fiber.New(fiber.NewCfgDefault(), sc)

	t.Run("ping", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/ping", nil)
		resp, err := app.Test(req)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected status: %d", resp.StatusCode)
		}
		var got map[string]any

		if err = json.NewDecoder(resp.Body).Decode(&got); err != nil {
			t.Fatalf("decode json: %v", err)
		}

		if got["message"] != "pong" {
			t.Fatalf("unexpected message: %#v", got["message"])
		}

		if got["status"] != float64(200) {
			t.Fatalf("unexpected status: %#v", got["status"])
		}
	})
	t.Run("CreateNewBook", func(t *testing.T) {

		body := map[string]any{
			"title": "test",
		}

		req := httptest.NewRequest("POST", "/books/createOne", NewBodyReader(body, t))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		defer resp.Body.Close()

		rep := map[string]any{}
		err = ReadBody(&rep, resp.Body, t)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected status: %d", resp.StatusCode)
		}
	})
}
