package mysql

import "time"

type MysqlConfig struct {
	Host     string
	Port     string
	User     string
	Pass     string
	Database string

	// соединения
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration

	// таймауты
	Timeout      time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	Loc          *time.Location
}

// получаем конфиг с дефолтными настройками
func NewConfig() *MysqlConfig {
	return &MysqlConfig{
		Host:            "localhost",
		Port:            "3306",
		User:            "root",
		Pass:            "root",
		Database:        "app",
		MaxOpenConns:    40,
		MaxIdleConns:    10,
		ConnMaxLifetime: time.Minute * 30,
		ConnMaxIdleTime: time.Minute * 10,
		Timeout:         time.Second * 3,
		ReadTimeout:     time.Second * 10,
		WriteTimeout:    time.Second * 10,
		Loc:             time.Local,
	}
}
