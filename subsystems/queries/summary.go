package queries

import (
	"ofam.dev/o-csv/subsystems/values"
	"strconv"
	"strings"
	"time"
)

type Summary struct{ source values.RowSource }

func NewSummary(source values.RowSource) *Summary { return &Summary{source: source} }
func (s *Summary) Evaluate() values.Statistics {
	each := []values.Statistic{}
	s.source.Columns().Each(func(p values.Property) bool { each = append(each, s.column(p)); return true })
	return values.NewStatistics(each, s.source.ItemCount())
}
func (s *Summary) column(property values.Property) values.Statistic {
	c := newColumnSummary()
	id := values.NewColumnID(property.ID())
	s.source.Rows().Each(func(row values.RowID) bool { cell, _ := s.source.Cell(row, id); c.Add(cell.Text()); return true })
	return values.NewStatistic(id, c.Metrics(property.Label()))
}

type columnSummary struct {
	kind         string
	empty, width int
	seen         map[string]bool
	lo, hi       string
	flo, fhi     float64
	numeric      bool
}

func newColumnSummary() *columnSummary {
	return &columnSummary{kind: "empty", seen: map[string]bool{}, numeric: true}
}
func (c *columnSummary) Add(value string) {
	c.width = max(c.width, len([]rune(value)))
	if strings.TrimSpace(value) == "" {
		c.empty++
		return
	}
	c.seen[value] = true
	c.kind = mergeType(c.kind, ValueType(value))
	c.numbers(value)
	if c.lo == "" || value < c.lo {
		c.lo = value
	}
	if value > c.hi {
		c.hi = value
	}
}
func (c *columnSummary) numbers(value string) {
	n, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || !c.numeric {
		c.numeric = false
		return
	}
	if len(c.seen) == 1 || n < c.flo {
		c.flo = n
	}
	if len(c.seen) == 1 || n > c.fhi {
		c.fhi = n
	}
}
func (c *columnSummary) Metrics(label string) map[string]any {
	lo, hi := c.lo, c.hi
	if c.kind == "int" || c.kind == "float" {
		lo = strconv.FormatFloat(c.flo, 'f', -1, 64)
		hi = strconv.FormatFloat(c.fhi, 'f', -1, 64)
	}
	return map[string]any{"name": label, "type": c.kind, "empty": c.empty, "distinct": len(c.seen), "min": lo, "max": hi, "width": c.width}
}
func ValueType(value string) string {
	value = strings.TrimSpace(value)
	if isBool(value) {
		return "bool"
	}
	if _, err := strconv.ParseInt(value, 10, 64); err == nil {
		return "int"
	}
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return "float"
	}
	if isDate(value) {
		return "date"
	}
	return "string"
}
func isBool(value string) bool {
	switch strings.ToLower(value) {
	case "true", "false", "yes", "no":
		return true
	}
	return false
}
func isDate(value string) bool {
	for _, layout := range []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "01/02/2006", "2006/01/02"} {
		if _, err := time.Parse(layout, value); err == nil {
			return true
		}
	}
	return false
}
func mergeType(a, b string) string {
	if a == "empty" || a == b {
		return b
	}
	if a == "int" && b == "float" || a == "float" && b == "int" {
		return "float"
	}
	return "string"
}

func (s *Summary) Statistics() values.Statistics { return s.Evaluate() }
func (s *Summary) Column(id values.ColumnID) values.Statistic {
	p, _ := s.source.Columns().ByID(id)
	return s.column(p)
}
func (s *Summary) Empty() bool { return s.source.ItemCount() == 0 }
