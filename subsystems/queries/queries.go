package queries

import "ofam.dev/o-csv/subsystems/values"

type Queries struct{}

func New() *Queries { return &Queries{} }
func (q *Queries) Evaluate(source values.RowSource, query values.Query) (values.DataPage, error) {
	return NewFilterPlan(source, query).Execute()
}
func (q *Queries) Summarize(source values.RowSource) values.Statistics {
	return NewSummary(source).Evaluate()
}
func Evaluate(source values.RowSource, query values.Query) (values.DataPage, error) {
	return NewFilterPlan(source, query).Execute()
}
func Summarize(source values.RowSource) values.Statistics { return NewSummary(source).Evaluate() }
