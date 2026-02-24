package metrics

import (
	"fiberExample/config"
	"fmt"
)

type PrometheusMetricsRepository struct {
}

func (I *PrometheusMetricsRepository) Inc(name string, tags *map[string]string) {
	fmt.Printf("sending inc metric with name: %s, and labels: %+v\n", name, tags)
}

func (I *PrometheusMetricsRepository) Dur(name string, duration float64, tags *map[string]string) {
	fmt.Printf("sending duration metric with name: %s, duration: %f, and labels: %+v\n", name, duration, tags)
}

func NewPrometheusMetricsRepository(c *config.Config) *PrometheusMetricsRepository {
	return &PrometheusMetricsRepository{}
}
