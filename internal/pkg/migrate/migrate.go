package migrate

import (
	"database/sql"
	"errors"
	"github.com/golang-migrate/migrate/v4"
	"log"
)

type Migrate struct {
	db *sql.DB
	m  *migrate.Migrate
}

func (m *Migrate) run(err error) {
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("migrations: no changes")
			return
		} else {
			log.Fatal(err)
		}

	}
	log.Println("migrations: OK")
}

// применить миграции
func (m *Migrate) Up() {
	m.run(m.m.Up())
}

// откатить все миграции
func (m *Migrate) Down() {
	m.run(m.m.Down())
}

// откатить 1 миграцию
func (m *Migrate) Down1() {
	m.run(m.m.Steps(-1))
}

// откатить 1 миграцию
func (m *Migrate) DownSteps(steps int) {
	if steps >= 0 {
		steps = 0
	}
	m.run(m.m.Steps(steps))
}

func (m *Migrate) Version() int {
	version, _, _ := m.m.Version()
	return int(version)
}
