package config

import (
	"fmt"
	"testing"
)

func TestNewConfig(t *testing.T) {
	cfg := NewConfig("./..", "APP")
	if cfg == nil {
		t.Error("config is nil")
	}
	if cfg.App.Env != "test" {
		t.Errorf("env is not local, got %s", cfg.App.Env)
	}
	fmt.Printf("%+v\n", cfg)
}
