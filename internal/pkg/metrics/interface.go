package metrics

type IMetrics interface {
	Inc(name string, tags *map[string]string)
	Dur(name string, duration float64, tags *map[string]string)
}
