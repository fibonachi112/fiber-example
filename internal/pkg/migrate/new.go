package migrate

import (
	"database/sql"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func New(db *sql.DB, cfg *Config) (*Migrate, error) {
	driver, err := mysql.WithInstance(db, &mysql.Config{
		MigrationsTable:  cfg.MigrationsTable,
		DatabaseName:     cfg.DatabaseName,
		NoLock:           cfg.NoLock,
		StatementTimeout: cfg.StatementTimeout,
	})

	if err != nil {
		return nil, err
	}

	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", cfg.MigrationsPath),
		cfg.DatabaseName,
		driver)

	if err != nil {
		return nil, err
	}

	migrateCmd := Migrate{db, m}
	return &migrateCmd, nil
}
