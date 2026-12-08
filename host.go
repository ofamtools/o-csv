package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"ofam.dev/o-csv/subsystems/automation"
	"ofam.dev/o-csv/subsystems/formats"
	"ofam.dev/o-csv/subsystems/queries"
	"ofam.dev/o-csv/subsystems/values"
	"strings"
)

func dispatchHost(intent values.Intent) values.Result {
	handlers := map[string]func(values.Intent) values.Result{"show": hostShow, "columns": hostColumns, "stats": hostStats, "query": hostQuery, "interactive": hostInteractive, "smoke": hostSmoke, "tutorial.build": hostTutorial}
	handler := handlers[intent.Verb()]
	if handler == nil {
		return hostFailure(fmt.Errorf("unknown operation %s", intent.Verb()))
	}
	return handler(intent)
}
func hostFailure(err error) values.Result {
	if err == nil {
		return values.NewResult(nil, nil)
	}
	return values.NewResult(nil, []values.Diagnostic{values.NewDiagnostic("host", err.Error())})
}
func hostOutput(output string) values.Result {
	return values.NewResult(values.PropertiesFromMap(map[string]any{"output": output}), nil)
}
func stringArg(intent values.Intent, key string) string {
	value := intent.Arg(key)
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
func sourceFormat(intent values.Intent) (values.Format, error) {
	delim, err := formats.ParseDelim(stringArg(intent, "delim"))
	return values.NewFormat("csv", delim, intent.Arg("no-header") != true, formats.NewCodec(formats.DecodeDelimited, formats.EncodeDelimited, formats.DetectDelim)), err
}
func hostInteractive(intent values.Intent) values.Result {
	format, err := sourceFormat(intent)
	if err != nil {
		return hostFailure(err)
	}
	_, app, err := newWorkspace(stringArg(intent, "file"), format)
	if err != nil {
		return hostFailure(err)
	}
	return hostFailure(app.Run())
}
func hostShow(intent values.Intent) values.Result {
	format, err := sourceFormat(intent)
	if err != nil {
		return hostFailure(err)
	}
	session, err := newHeadless(stringArg(intent, "file"), format)
	if err != nil {
		return hostFailure(err)
	}
	page, err := session.Query(intent.Args())
	if err != nil {
		return hostFailure(err)
	}
	return renderQuery(page, stringArg(intent, "format"))
}
func renderQuery(page values.DataPage, format string) values.Result {
	var data []byte
	var err error
	switch format {
	case "json":
		rows := projectRows(page)
		cols := projectColumns(page)
		data, err = json.MarshalIndent(map[string]any{"columns": cols, "rows": rows, "total": page.TotalItems(), "matched": page.MatchedItems()}, "", "  ")
	case "markdown":
		data, err = formats.EncodeMarkdown(page, values.Format{})
	case "table", "":
		data, err = formats.EncodeTable(page, values.Format{})
		data = append(data, []byte(fmt.Sprintf("(%d of %d rows)\n", page.ItemCount(), page.TotalItems()))...)
	default:
		return hostFailure(fmt.Errorf("output format: use json, table or markdown"))
	}
	if err != nil {
		return hostFailure(err)
	}
	return hostOutput(string(data))
}
func projectRows(source values.RowSource) []map[string]any {
	rows := []map[string]any{}
	keys := columnKeys(source.Columns())
	source.Rows().Each(func(id values.RowID) bool {
		row := map[string]any{}
		index := 0
		source.Columns().Each(func(p values.Property) bool {
			cell, _ := source.Cell(id, values.NewColumnID(p.ID()))
			row[keys[index]] = cell.Text()
			index++
			return true
		})
		rows = append(rows, row)
		return true
	})
	return rows
}
func projectColumns(source values.RowSource) []map[string]any {
	out := []map[string]any{}
	keys := columnKeys(source.Columns())
	index := 0
	source.Columns().Each(func(p values.Property) bool {
		out = append(out, map[string]any{"index": index, "letter": values.ColumnLetter(index), "name": p.Label(), "key": keys[index], "type": p.Kind()})
		index++
		return true
	})
	return out
}
func hostColumns(i values.Intent) values.Result { return hostSummary(i, false) }
func hostStats(i values.Intent) values.Result   { return hostSummary(i, true) }
func hostSummary(i values.Intent, stats bool) values.Result {
	format, err := sourceFormat(i)
	if err != nil {
		return hostFailure(err)
	}
	session, err := newHeadless(stringArg(i, "file"), format)
	if err != nil {
		return hostFailure(err)
	}
	source := session.Buffer().Snapshot()
	summary := queries.Summarize(source)
	columns := []map[string]any{}
	index := 0
	summary.Each(func(s values.Statistic) bool {
		metrics := s.Metrics()
		metrics["index"] = index
		metrics["letter"] = values.ColumnLetter(index)
		columns = append(columns, metrics)
		index++
		return true
	})
	if stringArg(i, "format") == "json" {
		var value any = columns
		if stats {
			value = map[string]any{"rows": summary.Rows(), "columns": summary.Columns(), "each": columns}
		}
		data, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			return hostFailure(err)
		}
		return hostOutput(string(data) + "\n")
	}
	var out bytes.Buffer
	for _, column := range columns {
		fmt.Fprintf(&out, "%s  %s  %s\n", column["letter"], column["name"], column["type"])
	}
	return hostOutput(out.String())
}
func hostQuery(i values.Intent) values.Result {
	if stringArg(i, "file") == "" {
		return values.NewResult(values.PropertiesFromMap(map[string]any{"items": []any{}, "total": 0}), nil)
	}
	format, err := sourceFormat(i)
	if err != nil {
		return hostFailure(err)
	}
	session, err := newHeadless(stringArg(i, "file"), format)
	if err != nil {
		return hostFailure(err)
	}
	page, err := session.Query(i.Args())
	if err != nil {
		return hostFailure(err)
	}
	items := []map[string]any{}
	page.Rows().Each(func(id values.RowID) bool {
		record, _ := session.Buffer().Record(id)
		items = append(items, map[string]any{"kind": record.Ref().Kind(), "id": record.Ref().ID(), "fields": values.PropertiesToMap(record.Properties())})
		return true
	})
	return values.NewResult(values.PropertiesFromMap(map[string]any{"items": items, "total": page.MatchedItems()}), nil)
}
func hostSmoke(i values.Intent) values.Result {
	format, err := sourceFormat(i)
	if err != nil {
		return hostFailure(err)
	}
	file := stringArg(i, "file")
	if file == "" {
		return smokeData([]byte("name,count\nann,2\nbo,3\n"), format)
	}
	session, err := newHeadless(file, format)
	if err != nil {
		return hostFailure(err)
	}
	return smokeSession(session)
}
func smokeData(data []byte, format values.Format) values.Result {
	dataset, err := formats.Decode(data, format)
	if err != nil {
		return hostFailure(err)
	}
	session, err := newDatasetSession(dataset, values.NewSource("sample.csv", format))
	if err != nil {
		return hostFailure(err)
	}
	return smokeSession(session)
}
func smokeSession(session interface {
	RenderANSI() string
	SendKey(string) error
	Dirty() bool
	HasOverlay() bool
}) values.Result {
	initial := session.RenderANSI()
	checks := []string{}
	for _, key := range []string{"j", "k", "?", "esc", "i", "esc"} {
		if err := session.SendKey(key); err != nil {
			return hostFailure(err)
		}
		checks = append(checks, "ok   key "+key)
	}
	if session.Dirty() || session.HasOverlay() {
		return hostFailure(fmt.Errorf("smoke left changed state"))
	}
	return hostOutput(initial + "\n" + strings.Join(checks, "\n") + fmt.Sprintf("\nsmoke: %d/%d checks passed\n", len(checks), len(checks)))
}
func hostTutorial(i values.Intent) values.Result {
	defs := effectiveCatalog()
	snapshot := defs.Snapshot()
	specPath := stringArg(i, "spec")
	outDir := stringArg(i, "out")
	video := i.Arg("vhs") == true
	tut, _ := snapshot.Get("tutorial", "default")
	if specPath == "" {
		specPath = fmt.Sprint(tut.Property("specPath"))
	}
	if outDir == "" {
		outDir = fmt.Sprint(tut.Property("outDir"))
	}
	auto, err := newAutomation(snapshot)
	if err != nil {
		return hostFailure(err)
	}
	capture, err := auto.Build(specPath, outDir, video)
	if err != nil {
		return hostFailure(err)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "built tutorial bundle in %s (%d sections, %d steps, %d captured frames)\n",
		capture.Path("dir"), capture.Sections(), capture.Steps(), capture.Captured())
	fmt.Fprintf(&out, "  html: %s\n  tape: %s\n  srt:  %s\n  data: %s\n",
		capture.Path("html"), capture.Path("tape"), capture.Path("srt"), capture.Path("data"))
	if mp4 := capture.Path("mp4"); mp4 != "" {
		fmt.Fprintf(&out, "  mp4:  %s\n", mp4)
	}
	return hostOutput(out.String())
}
func newAutomation(snapshot values.Definitions) (*automation.Automation, error) {
	bindingsList := []map[string]any{}
	for _, record := range snapshot.Records("binding") {
		bindingsList = append(bindingsList, record.PropertyMap())
	}
	bindingsJSON, err := json.Marshal(bindingsList)
	if err != nil {
		return nil, err
	}
	tut, _ := snapshot.Get("tutorial", "default")
	optionsJSON, err := json.Marshal(tut.PropertyMap())
	if err != nil {
		return nil, err
	}
	factory := func(launch values.Launch) (values.HeadlessSession, error) {
		format := values.NewFormat("csv", launch.Delimiter(), launch.Header(), formats.NewCodec(formats.DecodeDelimited, formats.EncodeDelimited, formats.DetectDelim))
		if launch.Path() == "" {
			dataset, err := formats.Decode([]byte("name,count\nann,2\nbo,3\n"), format)
			if err != nil {
				return nil, err
			}
			return newDatasetSession(dataset, values.NewSource("", format))
		}
		session, err := newHeadless(launch.Path(), format)
		if err != nil {
			return nil, err
		}
		return session, nil
	}
	return automation.New(factory, bindingsJSON, optionsJSON), nil
}
func columnKeys(columns values.Columns) []string {
	used := map[string]bool{}
	keys := []string{}
	index := 0
	columns.Each(func(p values.Property) bool {
		base := p.Label()
		if base == "" {
			base = values.ColumnLetter(index)
		}
		key := base
		for n := 2; used[key]; n++ {
			key = fmt.Sprintf("%s#%d", base, n)
		}
		used[key] = true
		keys = append(keys, key)
		index++
		return true
	})
	return keys
}
