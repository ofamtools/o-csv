package workspace

import (
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"strings"
)

// QueryPlan normalizes every input surface before the sole queries executor.
type QueryPlan struct {
	source      values.RowSource
	properties  values.Definition
	adapters    values.AdapterRegistry
	definitions values.Definitions
}

func NewQueryPlan(source values.RowSource, properties values.Definition, adapters values.AdapterRegistry, definitions values.Definitions) *QueryPlan {
	return &QueryPlan{source: source, properties: properties, adapters: adapters, definitions: definitions}
}
func (q *QueryPlan) Plan() (values.Query, error) {
	predicates, err := q.predicates()
	if err != nil {
		return values.Query{}, err
	}
	order, err := q.order()
	if err != nil {
		return values.Query{}, err
	}
	pagination, err := q.pagination()
	if err != nil {
		return values.Query{}, err
	}
	matcher, err := q.matcher()
	if err != nil {
		return values.Query{}, err
	}
	return values.NewQuery(predicates, text(q.properties.Property("mode")), order, pagination, matcher), nil
}
func (q *QueryPlan) predicates() ([]values.Predicate, error) {
	out := []values.Predicate{}
	for _, raw := range stringList(q.properties.Property("where")) {
		name, needle, ok := strings.Cut(raw, "~")
		if !ok {
			return nil, fmt.Errorf("--where %q: use COL~TEXT", raw)
		}
		column, err := q.source.Columns().Resolve(name)
		if err != nil {
			return nil, err
		}
		out = append(out, values.NewPredicate(column, needle, "match"))
	}
	if search := text(q.properties.Property("search")); search != "" {
		out = append(out, values.NewPredicate(values.NewColumnID(text(q.properties.Property("column"))), search, "match"))
	}
	return out, nil
}
func (q *QueryPlan) order() (values.Order, error) {
	key := text(q.properties.Property("sort"))
	descending, _ := q.properties.Property("desc").(bool)
	if key == "" {
		if descending {
			return values.Order{}, fmt.Errorf("--desc needs --sort COL")
		}
		return values.Order{}, nil
	}
	column, err := q.source.Columns().Resolve(key)
	direction := "ascending"
	if descending {
		direction = "descending"
	}
	return values.NewOrder(column, direction), err
}
func (q *QueryPlan) pagination() (*values.Pagination, error) {
	capacity := integer(q.properties.Property("limit"))
	offset := integer(q.properties.Property("offset"))
	if capacity < 0 || offset < 0 {
		return nil, fmt.Errorf("--limit and offset must be 0 or more")
	}
	if capacity == 0 && offset == 0 {
		return nil, nil
	}
	page := values.NewPagination(offset, capacity)
	return &page, nil
}
func (q *QueryPlan) matcher() (values.Matcher, error) {
	mode := text(q.properties.Property("mode"))
	if mode == "" {
		mode = "substring"
	}
	definition, ok := q.definitions.Get("matcher", mode)
	if !ok {
		return nil, fmt.Errorf("unknown match mode %q", mode)
	}
	adapter, ok := q.adapters.ByKey(text(definition.Property("adapter")))
	if !ok {
		return nil, fmt.Errorf("matcher adapter missing for %q", mode)
	}
	matcher, ok := adapter.Matcher()
	if !ok {
		return nil, fmt.Errorf("adapter %q has no matcher", mode)
	}
	return matcher, nil
}
func text(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
func integer(value any) int {
	switch v := value.(type) {
	case int:
		return v
	case float64:
		return int(v)
	case int64:
		return int(v)
	}
	return 0
}
func stringList(value any) []string {
	switch v := value.(type) {
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, len(v))
		for i, s := range v {
			out[i] = text(s)
		}
		return out
	}
	return nil
}
func definition(kind, id string, properties map[string]any) values.Definition {
	return values.NewDefinition(values.NewRef(kind, id), values.PropertiesFromMap(properties))
}
func intent(id string, args map[string]any) values.Intent {
	return values.NewIntent(id, values.PropertiesFromMap(args))
}
func success(properties map[string]any) values.Result {
	return values.NewResult(values.PropertiesFromMap(properties), nil)
}
func failure(err error) values.Result {
	if err == nil {
		return values.NewResult(nil, nil)
	}
	return values.NewResult(nil, []values.Diagnostic{values.NewDiagnostic("workspace", err.Error())})
}
