package mysql

import (
	"context"
	"database/sql"
	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	"log"
	"time"
)

func NewDsnConfig(cfg *MysqlConfig) mysql.Config {
	if cfg == nil {
		cfg = &MysqlConfig{}
	}
	if cfg.Loc == nil {
		cfg.Loc = time.Local
	}

	return mysql.Config{
		User:                 cfg.User,
		Passwd:               cfg.Pass,
		Net:                  "tcp",
		Addr:                 cfg.Host + ":" + cfg.Port,
		AllowNativePasswords: true,
		DBName:               cfg.Database,
		Loc:                  cfg.Loc,
		Timeout:              cfg.Timeout,
		ReadTimeout:          cfg.ReadTimeout,
		WriteTimeout:         cfg.WriteTimeout,
		ParseTime:            true,
		Params: map[string]string{
			"charset":   "utf8mb4",
			"collation": "utf8mb4_unicode_ci",
		},
	}
}

func New(cfg *MysqlConfig) (*sql.DB, error) {
	dsnConfig := NewDsnConfig(cfg)

	db, err := sql.Open("mysql", dsnConfig.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}

	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}

	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}

	if cfg.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}

	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err = db.PingContext(ctx)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("connect mysql success")
	return db, nil
}

func Close(db *sql.DB) {
	if db == nil {
		return
	}
	err := db.Close()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("close mysql success")
}
