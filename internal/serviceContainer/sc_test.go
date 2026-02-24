package serviceContainer

import (
	"fiberExample/config"
	"testing"
)

func TestSc(t *testing.T) {
	t.Run("new mysql", func(t *testing.T) {
		cfg := config.NewConfig("./../../", "APP")
		t.Log(cfg)

		sc := New(cfg)
		t.Log(sc)
	})
}
