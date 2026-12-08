package main

import (
	"os"
	"strings"
	"testing"

	"ofam.dev/o-csv/subsystems/formats"
	"ofam.dev/o-csv/subsystems/queries"
	"ofam.dev/o-csv/subsystems/values"
)

func TestDetectDelimiter(t *testing.T) {
	for _, c := range []struct {
		file  string
		delim rune
		cols  int
	}{
		{"testdata/cities.csv", ',', 7},
		{"testdata/scores.tsv", '\t', 3},
		{"testdata/parts.csv", ';', 3},
		{"testdata/hosts.psv", '|', 3},
	} {
		raw, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatal(err)
		}
		gotDelim := formats.DetectDelim(raw)
		if gotDelim != c.delim {
			t.Errorf("%s: delim %q, want %q", c.file, gotDelim, c.delim)
		}
		ds, err := formats.DecodeDelimited(raw, values.NewFormat("csv", 0, true, nil))
		if err != nil {
			t.Fatal(err)
		}
		if ds.Columns().ItemCount() != c.cols {
			t.Errorf("%s: cols %d, want %d", c.file, ds.Columns().ItemCount(), c.cols)
		}
	}
	if d := formats.DetectDelim([]byte("a;b;c\n\"x,y,z,w\";2;3\n4;5;6\n")); d != ';' {
		t.Fatalf("quoted commas: %q", d)
	}
	if d := formats.DetectDelim([]byte("name\nann\nbo\n")); d != ',' {
		t.Fatalf("single column: %q", d)
	}
}

func TestReadQuotesBOMRaggedAndNoHeader(t *testing.T) {
	ds, err := formats.DecodeDelimited([]byte("\ufeffa,b\n1,\"two, too\"\n3\n4,5,6\n"), values.NewFormat("csv", 0, true, nil))
	if err != nil {
		t.Fatal(err)
	}
	if ds.Columns().ItemCount() != 3 || ds.ItemCount() != 3 {
		t.Fatalf("dims = %dx%d, want 3x3", ds.ItemCount(), ds.Columns().ItemCount())
	}
	c2, _ := ds.Columns().At(2)
	if c2.Label() != "C" {
		t.Fatalf("ragged col label = %q, want C", c2.Label())
	}
	r0, _ := ds.Rows().At(0)
	cell, _ := ds.Cell(r0, values.NewColumnID("column:1"))
	if cell.Text() != "two, too" {
		t.Fatalf("quoted cell = %q", cell.Text())
	}

	noHdr, err := formats.DecodeDelimited([]byte("1|2\n3|4\n"), values.NewFormat("csv", 0, false, nil))
	if err != nil {
		t.Fatal(err)
	}
	h0, _ := noHdr.Columns().At(0)
	h1, _ := noHdr.Columns().At(1)
	if h0.Label() != "A" || h1.Label() != "B" || noHdr.ItemCount() != 2 {
		t.Fatalf("no header = %q %q rows=%d", h0.Label(), h1.Label(), noHdr.ItemCount())
	}

	forced, err := formats.DecodeDelimited([]byte("a,b\n1,2\n"), values.NewFormat("csv", ';', true, nil))
	if err != nil || forced.Columns().ItemCount() != 1 {
		t.Fatalf("forced delimiter: err=%v cols=%d", err, forced.Columns().ItemCount())
	}
}

func TestParseDelimAndLetters(t *testing.T) {
	for in, want := range map[string]rune{"": 0, "auto": 0, "tab": '\t', `\t`: '\t', ",": ',', "pipe": '|', "semicolon": ';', ":": ':'} {
		if got, err := formats.ParseDelim(in); err != nil || got != want {
			t.Errorf("ParseDelim(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := formats.ParseDelim("ab"); err == nil {
		t.Error("two characters accepted")
	}
	for i, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 27: "AB", 701: "ZZ", 702: "AAA"} {
		if got := values.ColumnLetter(i); got != want {
			t.Errorf("ColumnLetter(%d) = %s, want %s", i, got, want)
		}
	}
}

func TestSummarizeGuessesTypesAndNumericSort(t *testing.T) {
	raw, err := os.ReadFile("testdata/cities.csv")
	if err != nil {
		t.Fatal(err)
	}
	ds, err := formats.DecodeDelimited(raw, values.NewFormat("csv", ',', true, nil))
	if err != nil {
		t.Fatal(err)
	}
	summary := queries.Summarize(ds)
	if summary.Rows() != 10 || summary.Columns() != 7 {
		t.Fatalf("counts: rows=%d cols=%d", summary.Rows(), summary.Columns())
	}
	types := map[string]string{}
	summary.Each(func(stat values.Statistic) bool {
		m := stat.Metrics()
		if name, ok := m["name"].(string); ok {
			types[name], _ = m["type"].(string)
		}
		return true
	})
	for k, want := range map[string]string{"city": "string", "population": "int", "founded": "int", "capital": "bool", "notes": "string"} {
		if types[k] != want {
			t.Errorf("%s: type=%q want=%q", k, types[k], want)
		}
	}

	// Verify numeric-first, empties-last sort order through the unified queries peer.
	dsSort, err := formats.DecodeDelimited([]byte("k,v\n1,10\n2,\n3,9\n4,apple\n5,Banana\n6,2.5\n7,-1\n"), values.NewFormat("csv", ',', true, nil))
	if err != nil {
		t.Fatal(err)
	}
	page, err := queries.Evaluate(dsSort, values.NewQuery(nil, "substring", values.NewOrder(values.NewColumnID("column:1"), "ascending"), nil, queries.Substring()))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	page.Rows().Each(func(id values.RowID) bool {
		cell, _ := page.Cell(id, values.NewColumnID("column:1"))
		got = append(got, cell.Text())
		return true
	})
	want := []string{"-1", "2.5", "9", "10", "apple", "Banana", ""}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("sorted = %q, want %q", got, want)
	}
}

func TestRowCSVQuotes(t *testing.T) {
	ds, err := formats.DecodeDelimited([]byte("a,\"b, c\",\"say \"\"hi\"\"\"\n"), values.NewFormat("csv", ',', false, nil))
	if err != nil {
		t.Fatal(err)
	}
	out, err := formats.EncodeDelimited(ds, values.NewFormat("csv", ',', false, nil))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSuffix(string(out), "\n") != `a,"b, c","say ""hi"""` {
		t.Fatalf("EncodeDelimited = %q", string(out))
	}
}
