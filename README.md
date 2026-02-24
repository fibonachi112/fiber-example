## Пример микросервиса на го


как выполнить миграцию

```shell
go run cmd/migrate/migrate.go -cmd up
```

как откатить все миграции

```shell
go run cmd/migrate/migrate.go -cmd down
```

как откатить последнюю миграцию 

```shell
go run cmd/migrate/migrate.go -cmd down1
```

как откатить | накатить n миграций 

```shell
go run cmd/migrate/migrate.go -cmd step -steps 1 # накатываем 1 миграцию
go run cmd/migrate/migrate.go -cmd step -steps -1 # откатываем 1 миграцию
go run cmd/migrate/migrate.go -cmd step -steps -3 # откатываем 3 миграции
go run cmd/migrate/migrate.go -cmd step -steps 3 # накатываем 3 миграции
```

