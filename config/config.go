package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"path/filepath"
	"strings"
)

type App struct {
	Env  string `mapstructure:"env"`
	Name string `mapstructure:"name"`
}
type Mysql struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Pass     string `mapstructure:"pass"`
	Database string `mapstructure:"database"`
}
type Fiber struct {
	Host                  string `mapstructure:"host"`
	Port                  string `mapstructure:"port"`
	DisableStartupMessage bool   `mapstructure:"disableStartupMessage"`
	Prefork               bool   `mapstructure:"prefork"`
	ReadTimeout           int    `mapstructure:"readTimeout"`
	WriteTimeout          int    `mapstructure:"writeTimeout"`
}
type Config struct {
	App   App   `mapstructure:"app"`
	Mysql Mysql `mapstructure:"mysql"`
	Fiber Fiber `mapstructure:"fiber"`
}

func NewConfig(projectRoot string, envPrefix string) *Config {
	// получаем путь до env
	paths := filepath.Join(projectRoot, ".env")

	// делаем абсолютный путь
	abs, err := filepath.Abs(paths)
	if err != nil {
		fmt.Println("error while getting absolute path of .env file: ", err, "")
	}

	err = godotenv.Overload(abs)
	if err != nil {
		fmt.Println("No .env file found")
	}
	v := viper.New()
	// указываем название конфига и расширение
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	// указываем, где он лежит
	v.AddConfigPath(fmt.Sprintf("%s/config", projectRoot))
	// указываем правила парсинга ключей из env
	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	// загружаем env переменные
	v.AutomaticEnv()

	// читаем конфиг
	_ = v.ReadInConfig()

	// указываем, что перезаписать в yaml из env
	_ = v.BindEnv(
		"app.env",
		"app.name",
		"mysql.host",
		"mysql.port",
		"mysql.user",
		"mysql.pass",
		"mysql.database",
		"fiber.host",
		"fiber.port",
		"fiber.disableStartupMessage",
		"fiber.prefork",
		"fiber.readTimeout",
		"fiber.writeTimeout",
	)
	cfg := &Config{}

	// 5) unmarshal
	_ = v.Unmarshal(cfg)

	return cfg
}
