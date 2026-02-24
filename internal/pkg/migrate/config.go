package migrate

import "time"

type Config struct {
	MigrationsTable  string
	MigrationsPath   string
	DatabaseName     string
	NoLock           bool
	StatementTimeout time.Duration
}

func NewConfig() *Config {
	return &Config{
		MigrationsTable:  "migrations",
		MigrationsPath:   "app/migrations",
		DatabaseName:     "dbName",
		NoLock:           true,
		StatementTimeout: time.Second * 30,
	}
}
