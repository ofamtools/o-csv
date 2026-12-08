package formats

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"ofam.dev/o-csv/subsystems/values"
	"strings"
	"text/tabwriter"
)

func EncodeDelimited(source values.RowSource, format values.Format) ([]byte, error) {
	var out bytes.Buffer
	writer := csv.NewWriter(&out)
	if format.Delimiter() != 0 {
		writer.Comma = format.Delimiter()
	}
	put := func(row []string) error {
		if len(row) == 1 && row[0] == "" {
			writer.Flush()
			if err := writer.Error(); err != nil {
				return err
			}
			_, err := out.WriteString("\"\"\n")
			return err
		}
		return writer.Write(row)
	}
	if format.Header() {
		if err := put(cellLabels(source)); err != nil {
			return nil, err
		}
	}
	var result error
	source.Rows().Each(func(id values.RowID) bool { result = put(cellValues(source, id)); return result == nil })
	if result != nil {
		return nil, result
	}
	writer.Flush()
	return out.Bytes(), writer.Error()
}
func labels(source values.RowSource) []string {
	out := []string{}
	source.Columns().Each(func(p values.Property) bool { out = append(out, p.Label()); return true })
	return out
}
func cells(source values.RowSource, id values.RowID) []string {
	out := []string{}
	source.Columns().Each(func(p values.Property) bool {
		cell, _ := source.Cell(id, values.NewColumnID(p.ID()))
		out = append(out, cell.Text())
		return true
	})
	return out
}
func RowCSV(row []string, delimiter rune) string {
	if len(row) == 1 && row[0] == "" {
		return `""`
	}
	var out bytes.Buffer
	w := csv.NewWriter(&out)
	if delimiter != 0 {
		w.Comma = delimiter
	}
	_ = w.Write(row)
	w.Flush()
	return strings.TrimRight(out.String(), "\r\n")
}
func EncodeJSON(source values.RowSource, format values.Format) ([]byte, error) {
	keys := UniqueKeys(source.Columns(), nil)
	rows := []map[string]string{}
	source.Rows().Each(func(id values.RowID) bool {
		row := map[string]string{}
		for i, value := range cells(source, id) {
			row[keys[i]] = value
		}
		rows = append(rows, row)
		return true
	})
	return json.MarshalIndent(rows, "", "  ")
}

// UniqueKeys preserves unique labels and allocates collision-free identities without discarding columns.
func UniqueKeys(columns values.Columns, reserved []string) []string {
	used := map[string]bool{}
	for _, key := range reserved {
		used[key] = true
	}
	out := []string{}
	columns.Each(func(p values.Property) bool {
		key := p.Label()
		if used[key] {
			key = p.ID()
		}
		base := key
		for suffix := 2; used[key]; suffix++ {
			key = fmt.Sprintf("%s:%d", base, suffix)
		}
		used[key] = true
		out = append(out, key)
		return true
	})
	return out
}
func EncodeMarkdown(source values.RowSource, format values.Format) ([]byte, error) {
	var out strings.Builder
	write := func(row []string) {
		escaped := make([]string, len(row))
		for i, cell := range row {
			escaped[i] = strings.NewReplacer("|", "\\|", "\n", "<br>", "\r", "").Replace(cell)
		}
		out.WriteString("| " + strings.Join(escaped, " | ") + " |\n")
	}
	write(labels(source))
	bars := make([]string, source.Columns().ItemCount())
	for i := range bars {
		bars[i] = "---"
	}
	write(bars)
	source.Rows().Each(func(id values.RowID) bool { write(cells(source, id)); return true })
	return []byte(out.String()), nil
}
func EncodeTable(source values.RowSource, format values.Format) ([]byte, error) {
	var out bytes.Buffer
	w := tabwriter.NewWriter(&out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, strings.Join(labels(source), "\t"))
	source.Rows().Each(func(id values.RowID) bool { fmt.Fprintln(w, strings.Join(cells(source, id), "\t")); return true })
	err := w.Flush()
	return out.Bytes(), err
}

func cellLabels(source values.RowSource) []string {
	out := []string{}
	source.Columns().Each(func(p values.Property) bool {
		if p.StorageRole() == "cell" {
			out = append(out, p.Label())
		}
		return true
	})
	return out
}
func cellValues(source values.RowSource, id values.RowID) []string {
	out := []string{}
	source.Columns().Each(func(p values.Property) bool {
		if p.StorageRole() == "cell" {
			cell, _ := source.Cell(id, values.NewColumnID(p.ID()))
			out = append(out, cell.Text())
		}
		return true
	})
	return out
}
