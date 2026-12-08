package values

type Statistic struct {
	property ColumnID
	metrics  map[string]any
}

func NewStatistic(property ColumnID, metrics map[string]any) Statistic {
	return Statistic{property: property, metrics: cloneJSON(metrics).(map[string]any)}
}
func (s Statistic) Property() ColumnID            { return s.property }
func (s Statistic) Metric(key string) (any, bool) { v, ok := s.metrics[key]; return cloneJSON(v), ok }
func (s Statistic) Metrics() map[string]any       { return cloneJSON(s.metrics).(map[string]any) }

type Statistics struct {
	rows, columns int
	each          []Statistic
}

func NewStatistics(each []Statistic, total int) Statistics {
	return Statistics{rows: total, columns: len(each), each: cloneValues(each)}
}
func (s Statistics) TotalItems() int { return s.rows }
func (s Statistics) Rows() int       { return s.rows }
func (s Statistics) Columns() int    { return s.columns }
func (s Statistics) Each(visit func(Statistic) bool) {
	for _, v := range s.each {
		if !visit(v) {
			return
		}
	}
}
