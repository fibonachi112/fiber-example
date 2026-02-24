## пакет для работы с миграциями


пример использования

```go
package main

import (
	migratePkg "fiberExample/internal/pkg/migrate"
	mysqlPkg "fiberExample/internal/pkg/mysql"
	"flag"
	"fmt"
)

func main() {
	var cmd = flag.String("cmd", "up", "up|down|down1|steps|version")
	var steps = flag.Int("steps", 1, "steps count for cmd=steps (positive up, negative down)")
	flag.Parse()

	dbConfig := mysqlPkg.NewConfig()
	dbConfig.Database = "fiber_tutorial"

	db, err := mysqlPkg.New(*dbConfig)
	defer mysqlPkg.Close(db)
	if err != nil {
		panic(err)
	}

	migrateCfg := migratePkg.NewConfig()
	migrateCfg.DatabaseName = dbConfig.Database
	migrateCfg.MigrationsPath = "./migrations"

	migrate, err := migratePkg.New(db, migrateCfg)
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

```