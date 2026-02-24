## Пакет для работы с mysql

пример использования

```go
	dbConfig := mysqlPkg.NewConfig()
	dbConfig.Database = "fiber_tutorial"

	db, err := mysqlPkg.New(*dbConfig)
	defer mysqlPkg.Close(db)
	if err != nil {
		panic(err)
	}
```