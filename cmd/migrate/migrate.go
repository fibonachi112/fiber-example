package main

import (
	"fiberExample/config"
	migratePkg "fiberExample/internal/pkg/migrate"
	"fiberExample/internal/serviceContainer"
	"flag"
	"fmt"
)

func main() {
	var cmd = flag.String("cmd", "up", "up|down|down1|steps|version")
	var steps = flag.Int("steps", 1, "steps count for cmd=steps (positive up, negative down)")
	flag.Parse()

	cfg := config.NewConfig("./", "APP")
	sc := serviceContainer.New(cfg)

	migrateCfg := migratePkg.NewConfig()

	migrateCfg.DatabaseName = sc.GetCfg().Mysql.Database
	migrateCfg.MigrationsPath = "./migrations"

	migrate, err := migratePkg.New(sc.GetMysql(), migrateCfg)
	if err != nil {
		panic(err)
	}

	switch *cmd {
	case "up":
		migrate.Up()
	case "down":
		migrate.Down()
	case "down1":
		migrate.Down1()
	case "steps":
		migrate.DownSteps(*steps)
	case "version":
		fmt.Println(migrate.Version())
	}
}
