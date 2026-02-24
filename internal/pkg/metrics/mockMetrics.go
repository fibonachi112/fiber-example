package metrics

import (
	"fmt"
	"time"
)

type IncMetric struct {
	Name string
	Tags *map[string]string
}

type DurMetric struct {
	Name string
	Tags *map[string]string
}

type MockMetrics struct {
	IncMetrics map[IncMetric]int
	DurMetrics map[DurMetric][]time.Duration
}

func (m *MockMetrics) Inc(name string, tags *map[string]string) {
	m.IncMetrics[IncMetric{name, tags}]++
	fmt.Printf("sending inc metric with name: %s, and labels: %+v\n", name, tags)
}

func (m *MockMetrics) Dur(name string, duration float64, tags *map[string]string) {
	m.DurMetrics[DurMetric{name, tags}] = append(m.DurMetrics[DurMetric{name, tags}], time.Duration(duration))
	fmt.Printf("sending duration metric with name: %s, duration: %f, and labels: %+v\n", name, duration, tags)
}

func NewMockMetrics() *MockMetrics {
	return &MockMetrics{make(map[IncMetric]int), make(map[DurMetric][]time.Duration)}
}
