package formats

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"ofam.dev/o-csv/subsystems/values"
	"strings"
)

func DecodeDelimited(data []byte, format values.Format) (values.Dataset, error) {
	delimiter := format.Delimiter()
	if delimiter == 0 {
		delimiter = DetectDelim(sample(data))
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma, reader.FieldsPerRecord, reader.LazyQuotes = delimiter, -1, true
	rows, err := readRecords(reader)
	if err != nil {
		return values.Dataset{}, err
	}
	return dataset(rows, format.Header()), nil
}
func sample(data []byte) []byte {
	out := data[:min(len(data), 64<<10)]
	if i := bytes.LastIndexByte(out, '\n'); i > 0 {
		return out[:i+1]
	}
	return out
}
func readRecords(reader *csv.Reader) ([][]string, error) {
	rows := [][]string{}
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 && len(row) > 0 {
			row[0] = strings.TrimPrefix(row[0], "\ufeff")
		}
		rows = append(rows, row)
	}
}
func dataset(rows [][]string, header bool) values.Dataset {
	labels := []string{}
	if header && len(rows) > 0 {
		labels, rows = rows[0], rows[1:]
	}
	width := len(labels)
	for _, row := range rows {
		width = max(width, len(row))
	}
	for len(labels) < width {
		labels = append(labels, values.ColumnLetter(len(labels)))
	}
	columns := makeColumns(labels)
	records := make([]values.Record, 0, len(rows))
	for i, row := range rows {
		records = append(records, makeRecord(i, row, columns))
	}
	return values.NewDataset(records, columns, values.NewRevision(0))
}
func makeColumns(labels []string) values.Columns {
	properties := make([]values.Property, len(labels))
	for i, label := range labels {
		properties[i] = values.NewStoredProperty(fmt.Sprintf("column:%d", i), label, "string", "cell", "", nil)
	}
	return values.NewColumns(properties)
}
func makeRecord(index int, row []string, columns values.Columns) values.Record {
	properties := []values.Property{}
	i := 0
	columns.Each(func(p values.Property) bool {
		value := ""
		if i < len(row) {
			value = row[i]
		}
		properties = append(properties, p.Bind(value))
		i++
		return true
	})
	return values.NewRecord(values.NewRef("", fmt.Sprint(index)), properties)
}
