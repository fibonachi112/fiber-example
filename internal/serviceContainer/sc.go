package serviceContainer

import (
	"database/sql"
	"fiberExample/config"
	"fiberExample/internal/pkg/logger"
	"fiberExample/internal/pkg/metrics"
	"fiberExample/internal/pkg/mysql"
	"fiberExample/internal/repositories"
	"fiberExample/internal/services/books/createOne"
	"sync"
)

type IServiceContainer interface {
	GetCfg() *config.Config
	GetMysql() *sql.DB
	GetLogger() (log logger.ILogger)
	GetMetrics() metrics.IMetrics
	GetBooksRepo() repositories.IBooksRepository
	GetCreateBookUseCase() createOne.ICreateNewBookUseCase
	CloseMysql()
}

func (s *ServiceContainer) CloseMysql() {
	if s.mysqlDb != nil {
		e := s.mysqlDb.Close()
		if e != nil {
			s.GetLogger().Error("error occured while closing mysql connection", e)
		}
	}
}

type ServiceContainer struct {
	cfg                    *config.Config
	mysqlSyncOnce          sync.Once
	loggerSyncOnce         sync.Once
	booksRepoSyncOnce      sync.Once
	metricsSyncOnce        sync.Once
	newBookUseCaseSyncOnce sync.Once
	validation2Once        sync.Once
	mysqlDb                *sql.DB
	logger                 logger.ILogger
	metrics                metrics.IMetrics
	booksRepo              repositories.IBooksRepository
	newBookUseCase         createOne.ICreateNewBookUseCase
}

var ()

func New(cfg *config.Config) *ServiceContainer {
	if cfg == nil {
		panic("config for service container is nil")
	}
	c := &ServiceContainer{}
	c.cfg = cfg
	return c
}

func (s *ServiceContainer) GetMysql() *sql.DB {
	s.mysqlSyncOnce.Do(func() {
		if s.mysqlDb == nil && s.GetCfg().App.Env != "test" {
			var err error
			dbCfg := mysql.NewConfig()
			dbCfg.Host = s.cfg.Mysql.Host
			dbCfg.Port = s.cfg.Mysql.Port
			dbCfg.Database = s.cfg.Mysql.Database

			s.mysqlDb, err = mysql.New(dbCfg)
			if err != nil {
				panic(err)
			}
		}
	})
	return s.mysqlDb
}

func (s *ServiceContainer) GetLogger() (log logger.ILogger) {
	s.loggerSyncOnce.Do(func() {
		if s.logger == nil {
			switch s.GetCfg().App.Env {
			case "test":
				s.logger = logger.NewMockLogger()
			default:
				s.logger = logger.NewLogger(s.cfg)
			}
		}
	})
	return s.logger
}

func (s *ServiceContainer) GetMetrics() metrics.IMetrics {
	s.metricsSyncOnce.Do(func() {
		if s.metrics == nil {
			switch s.GetCfg().App.Env {
			case "test":
				s.metrics = metrics.NewMockMetrics()
			default:
				s.metrics = metrics.NewPrometheusMetricsRepository(s.cfg)
			}
		}
	})

	return s.metrics
}

func (s *ServiceContainer) GetBooksRepo() repositories.IBooksRepository {
	s.booksRepoSyncOnce.Do(func() {
		if s.booksRepo == nil {
			switch s.GetCfg().App.Env {
			case "test":
				s.booksRepo = repositories.NewMockBookRepository(repositories.FLOW_TYPE_CREATE_ONE_SUCCESS)
			default:
				s.booksRepo = repositories.NewMysqlBooksRepository(s.GetMysql())
			}
		}
	})
	return s.booksRepo
}

func (s *ServiceContainer) GetCfg() *config.Config {
	return s.cfg
}

func (s *ServiceContainer) GetCreateBookUseCase() createOne.ICreateNewBookUseCase {
	s.newBookUseCaseSyncOnce.Do(func() {
		if s.newBookUseCase == nil {
			s.newBookUseCase = createOne.New(s.GetBooksRepo(), s.GetLogger(), s.GetMetrics())

		}
	})
	return s.newBookUseCase
}
