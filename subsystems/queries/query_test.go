package queries

import (
	"ofam.dev/o-csv/subsystems/formats"
	"ofam.dev/o-csv/subsystems/values"
	"reflect"
	"testing"
)

func fixture(t *testing.T) values.Dataset {
	t.Helper()
	d, err := formats.DecodeDelimited([]byte("name,n\nAlpha,10\nbeta,2\nALPHA,2.0\nblank,\n"), values.NewFormat("csv", ',', true, nil))
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func ids(page values.DataPage) []string {
	out := []string{}
	page.Each(func(id values.RowID) bool { out = append(out, id.String()); return true })
	return out
}
func TestFilterSortPageParity(t *testing.T) {
	d := fixture(t)
	column, _ := d.Columns().Resolve("n")
	name, _ := d.Columns().Resolve("NAME")
	page := values.NewPagination(0, 1)
	query := values.NewQuery([]values.Predicate{values.NewPredicate(name, "alpha", "contains")}, "substring", values.NewOrder(column, "asc"), &page, Substring())
	got, err := Evaluate(d, query)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(got), []string{"2"}) || got.TotalItems() != 4 || got.MatchedItems() != 2 || got.ItemCount() != 1 || !got.HasNext() {
		t.Fatalf("bad page %v %d/%d/%d", ids(got), got.TotalItems(), got.MatchedItems(), got.ItemCount())
	}
}
func TestSortStableNumericAndBlank(t *testing.T) {
	d := fixture(t)
	column, _ := d.Columns().Resolve("2")
	for _, tt := range []struct {
		direction string
		want      []string
	}{{"asc", []string{"1", "2", "0", "3"}}, {"desc", []string{"3", "0", "1", "2"}}} {
		got, err := Evaluate(d, values.NewQuery(nil, "substring", values.NewOrder(column, tt.direction), nil, Substring()))
		if err != nil || !reflect.DeepEqual(ids(got), tt.want) {
			t.Fatalf("%s: %v %v", tt.direction, ids(got), err)
		}
	}
}
func TestMatcherErrorsAndSummaryScope(t *testing.T) {
	d := fixture(t)
	query := values.NewQuery([]values.Predicate{values.NewPredicate(values.ColumnID{}, "[", "regex")}, "regex", values.Order{}, nil, Regex())
	page, err := Evaluate(d, query)
	if err == nil || page.ItemCount() != 0 {
		t.Fatal("invalid regex fell back")
	}
	query = values.NewQuery([]values.Predicate{values.NewPredicate(values.ColumnID{}, "bt", "fuzzy")}, "fuzzy", values.Order{}, nil, Fuzzy())
	page, err = Evaluate(d, query)
	if err != nil || page.ItemCount() != 1 {
		t.Fatal("fuzzy mismatch", err)
	}
	if Summarize(d).TotalItems() != 4 || Summarize(page).TotalItems() != 1 {
		t.Fatal("summary lost explicit scope")
	}
}
