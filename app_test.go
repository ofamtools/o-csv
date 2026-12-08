package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"ofam.dev/o-csv/subsystems/formats"
	"ofam.dev/o-csv/subsystems/values"
	"ofam.dev/o-csv/subsystems/workspace"
)

func openSession(t *testing.T, path string, delim rune, header bool) *workspace.Session {
	t.Helper()
	format := values.NewFormat("csv", delim, header, formats.NewCodec(formats.DecodeDelimited, formats.EncodeDelimited, formats.DetectDelim))
	session, err := newHeadless(path, format)
	if err != nil {
		t.Fatalf("newHeadless(%q): %v", path, err)
	}
	if err := session.Resize(120, 32); err != nil {
		t.Fatalf("resize: %v", err)
	}
	return session
}

func sendKeys(t *testing.T, s *workspace.Session, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if err := s.SendKey(k); err != nil {
			t.Fatalf("SendKey(%q): %v", k, err)
		}
	}
}

func plainFrame(s *workspace.Session) string {
	return ansi.Strip(s.RenderANSI())
}

// TestBehavioralInvariants verifies the Shared Subsystems Contract invariants:
// single active golden focus vs paired selected.inactive, bidirectional LocationPair sync,
// zero state mutation on Render, breadcrumb trail placement opt-out, overlay focus trap
// and binding isolation, and universal editable properties.
func TestBehavioralInvariants(t *testing.T) {
	s := openSession(t, "testdata/cities.csv", 0, true)

	// 1. Exclusive golden focus (#f59e0b -> 38;2;245;158;11) vs paired selected.inactive (#2d3352 -> 48;2;45;51;82).
	if got := s.Focus(); got != "grid" {
		t.Fatalf("initial focus = %q, want grid", got)
	}
	rawGrid := s.RenderANSI()
	if !strings.Contains(rawGrid, "38;2;245;158;11") {
		t.Fatalf("expected golden focus ANSI color in focused grid frame")
	}
	if !strings.Contains(rawGrid, "48;2;45;51;82") {
		t.Fatalf("expected selected.inactive ANSI background in unfocused paired detail pane")
	}
	plainGrid := plainFrame(s)
	if !strings.Contains(plainGrid, "┏━ Rows") || !strings.Contains(plainGrid, "╭─ Row detail") {
		t.Fatalf("expected exclusive thick border on focused grid and thin border on unfocused detail:\n%s", plainGrid)
	}

	// Switch focus to detail via Tab: exclusive golden border moves to detail, grid falls back to inactive.
	sendKeys(t, s, "tab")
	if got := s.Focus(); got != "detail" {
		t.Fatalf("after tab focus = %q, want detail", got)
	}
	rawDetail := s.RenderANSI()
	plainDetail := plainFrame(s)
	if !strings.Contains(rawDetail, "38;2;245;158;11") || !strings.Contains(rawDetail, "48;2;45;51;82") {
		t.Fatalf("expected golden focus and inactive selection ANSI codes after switching focus to detail")
	}
	if !strings.Contains(plainDetail, "╭─ Rows") || !strings.Contains(plainDetail, "┏━ Row detail") {
		t.Fatalf("expected golden focus to move exclusively to detail pane:\n%s", plainDetail)
	}

	// 2. Bidirectional paired-location sync: moving in detail updates grid column; moving in grid updates detail row.
	beforeCol := s.Locations().Row().Column().String()
	sendKeys(t, s, "j", "j")
	afterCol := s.Locations().Row().Column().String()
	if afterCol == beforeCol || s.Locations().Detail().Column().String() != afterCol {
		t.Fatalf("detail motion did not sync paired column: before=%q after=%q detail=%q", beforeCol, afterCol, s.Locations().Detail().Column().String())
	}
	sendKeys(t, s, "shift+tab")
	if got := s.Focus(); got != "grid" {
		t.Fatalf("after shift+tab focus = %q, want grid", got)
	}
	beforeRow := s.Locations().Row().Row().String()
	sendKeys(t, s, "j")
	afterRow := s.Locations().Row().Row().String()
	if afterRow == beforeRow || s.Locations().Detail().Row().String() != afterRow {
		t.Fatalf("grid motion did not sync paired row: before=%q after=%q detail=%q", beforeRow, afterRow, s.Locations().Detail().Row().String())
	}
	if !strings.Contains(plainFrame(s), "Osaka") {
		t.Fatalf("detail pane did not reflect newly selected row Osaka")
	}

	// 3. Zero state mutation during RenderANSI.
	revBefore := s.Buffer().Revision()
	locBefore := s.Locations()
	f1 := s.RenderANSI()
	f2 := s.RenderANSI()
	if f1 != f2 || s.Buffer().Revision() != revBefore || s.Locations() != locBefore || s.Dirty() {
		t.Fatalf("RenderANSI mutated state or produced non-deterministic output")
	}

	// 4. Native breadcrumb trail and declarative trail.placement opt-out (header / title / off).
	if !strings.Contains(plainFrame(s), "testdata/cities.csv ›") {
		t.Fatalf("expected breadcrumb trail in header placement:\n%s", plainFrame(s))
	}
	if res := s.Apply(values.NewIntent("setting.set", values.PropertiesFromMap(map[string]any{"key": "trail.placement", "value": "off"}))); res.Error() != nil {
		t.Fatal(res.Error())
	}
	sendKeys(t, s, "k")
	if strings.Contains(plainFrame(s), "testdata/cities.csv ›") {
		t.Fatalf("trail still rendered when trail.placement=off:\n%s", plainFrame(s))
	}
	_ = s.Apply(values.NewIntent("setting.set", values.PropertiesFromMap(map[string]any{"key": "trail.placement", "value": "header"})))

	// 5. Overlay focus trap and binding isolation: normal-mode keys must not leak through form/palette overlays.
	sendKeys(t, s, "i")
	if !s.HasOverlay() || s.Overlay() != "form" || s.Focus() != "form" {
		t.Fatalf("expected trapped form overlay: has=%v overlay=%q focus=%q", s.HasOverlay(), s.Overlay(), s.Focus())
	}
	// Typing 'q' inside form must insert into field, NOT quit app.
	sendKeys(t, s, "q")
	if s.Quitting() {
		t.Fatalf("normal-mode quit leaked through form overlay")
	}
	sendKeys(t, s, "esc")
	if s.HasOverlay() || s.Focus() != "grid" {
		t.Fatalf("closing form did not restore grid focus: has=%v focus=%q", s.HasOverlay(), s.Focus())
	}

	// 6. Universal editable properties: metadata (row, kind, file) AND cell properties are all editable via one Change.
	firstID := s.Locations().Row().Row()
	rec, ok := s.Buffer().Record(firstID)
	if !ok {
		t.Fatalf("missing first record %q", firstID.String())
	}
	if len(rec.Properties()) != 10 {
		t.Fatalf("expected 10 universal properties (3 metadata + 7 CSV cells), got %d", len(rec.Properties()))
	}
	// Mutate metadata property ("file") and cell property ("city") through the exact same property.change verb.
	if res := s.Apply(values.NewIntent("property.change", values.PropertiesFromMap(map[string]any{"property": "file", "value": "renamed.csv"}))); res.Error() != nil {
		t.Fatalf("metadata property.change failed: %v", res.Error())
	}
	if res := s.Apply(values.NewIntent("property.change", values.PropertiesFromMap(map[string]any{"property": "column:0", "value": "Edo"}))); res.Error() != nil {
		t.Fatalf("cell property.change failed: %v", res.Error())
	}
	updated, _ := s.Buffer().Record(firstID)
	fileProp, _ := updated.Property("file")
	cityProp, _ := updated.Property("column:0")
	if fileProp.Value() != "renamed.csv" || cityProp.Value() != "Edo" {
		t.Fatalf("universal property edit failed: file=%v city=%v", fileProp.Value(), cityProp.Value())
	}
	// Serializing CSV encodes ONLY storageRole == "cell" (never leaks Row/Kind/File metadata columns).
	encoded, err := formats.EncodeDelimited(s.Buffer().Snapshot(), s.Source().Format())
	if err != nil {
		t.Fatal(err)
	}
	firstLine := strings.SplitN(string(encoded), "\n", 2)[0]
	if firstLine != "city,country,population,area_km2,founded,capital,notes" {
		t.Fatalf("CSV header leaked metadata columns: %q", firstLine)
	}
	if !strings.Contains(string(encoded), "Edo,Japan,") {
		t.Fatalf("CSV serialization missing updated cell value Edo")
	}
}

func TestFilterModesColumnAndInvalidRegex(t *testing.T) {
	s := openSession(t, "testdata/cities.csv", 0, true)

	// Substring filter across all columns.
	sendKeys(t, s, "/", "J", "a", "p", "a", "n", "enter")
	if !strings.Contains(plainFrame(s), "3/10 rows") {
		t.Fatalf("substring filter expected 3/10 rows:\n%s", plainFrame(s))
	}

	// Clear filter restores all 10 rows.
	sendKeys(t, s, "esc")
	if !strings.Contains(plainFrame(s), "10/10 rows") {
		t.Fatalf("clear filter did not restore 10/10 rows:\n%s", plainFrame(s))
	}

	// Cycle match mode: substring -> fuzzy -> regex.
	sendKeys(t, s, "ctrl+m")
	if !strings.Contains(plainFrame(s), "match mode: fuzzy") {
		t.Fatalf("first ctrl+m should switch to fuzzy:\n%s", plainFrame(s))
	}
	sendKeys(t, s, "ctrl+m")
	if !strings.Contains(plainFrame(s), "match mode: regex") {
		t.Fatalf("second ctrl+m should switch to regex:\n%s", plainFrame(s))
	}

	// Invalid regex sets status error without panicking or losing the dataset.
	sendKeys(t, s, "/", "[", "enter")
	if s.Buffer().Snapshot().ItemCount() != 10 {
		t.Fatalf("invalid regex mutated underlying buffer")
	}
	sendKeys(t, s, "esc")
	if !strings.Contains(plainFrame(s), "10/10 rows") {
		t.Fatalf("clearing invalid regex did not restore rows:\n%s", plainFrame(s))
	}
}

func TestSortAndCounts(t *testing.T) {
	s := openSession(t, "testdata/cities.csv", 0, true)

	// Move to population column (Row=0, Kind=1, File=2, city=3, country=4, population=5).
	sendKeys(t, s, "5", "l")
	sendKeys(t, s, "s")
	if !strings.Contains(plainFrame(s), "sorted ascending") {
		t.Fatalf("expected sorted ascending:\n%s", plainFrame(s))
	}
	// Smallest population in cities.csv is 286000 (Bergen).
	firstRow := s.Locations().Row().Row()
	cell, _ := s.Buffer().Snapshot().Cell(firstRow, values.NewColumnID("column:0"))
	if cell.Text() != "Bergen" {
		t.Fatalf("ascending sort first city = %q, want Bergen", cell.Text())
	}

	// Descending sort brings largest population (15388000, Lagos) to top.
	sendKeys(t, s, "s")
	firstRow = s.Locations().Row().Row()
	cell, _ = s.Buffer().Snapshot().Cell(firstRow, values.NewColumnID("column:0"))
	if cell.Text() != "Lagos" {
		t.Fatalf("descending sort first city = %q, want Lagos", cell.Text())
	}

	// Third press returns to file order (Tokyo).
	sendKeys(t, s, "s")
	firstRow = s.Locations().Row().Row()
	cell, _ = s.Buffer().Snapshot().Cell(firstRow, values.NewColumnID("column:0"))
	if cell.Text() != "Tokyo" {
		t.Fatalf("file order first city = %q, want Tokyo", cell.Text())
	}
}

func TestFormEditUndoRedoSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.tsv")
	raw := "1\talpha\n2\tbeta\n"
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	s := openSession(t, path, '\t', false)

	// Navigate to first cell column (index 3 after Row, Kind, File) and open form.
	sendKeys(t, s, "3", "l", "i")
	if !s.HasOverlay() || s.Overlay() != "form" {
		t.Fatalf("expected form overlay")
	}
	sendKeys(t, s, "ctrl+u", "9", "9", "enter")
	if !s.Dirty() {
		t.Fatalf("expected dirty state after form submit")
	}
	// Undo -> clean, redo -> dirty, insert blank row, save atomically.
	sendKeys(t, s, "u")
	if s.Dirty() {
		t.Fatalf("expected clean state after undo")
	}
	sendKeys(t, s, "ctrl+r", "o", "ctrl+s")
	if s.Dirty() {
		t.Fatalf("expected clean state after save")
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "99\talpha\n\t\n2\tbeta\n"
	if string(saved) != want {
		t.Fatalf("saved TSV = %q, want %q", string(saved), want)
	}
}

func TestDetailSplitToggleResizeAndYank(t *testing.T) {
	s := openSession(t, "testdata/cities.csv", 0, true)

	if s.Setting("show.layout") != "split" {
		t.Fatalf("default show.layout = %v, want split", s.Setting("show.layout"))
	}
	sendKeys(t, s, "ctrl+w", ">")
	if r, _ := s.Setting("detailRatio").(float64); r <= 0.6 {
		t.Fatalf("split.grow did not increase detailRatio: %v", r)
	}
	sendKeys(t, s, "ctrl+w", "=")
	if r, _ := s.Setting("detailRatio").(float64); r != 0.6 {
		t.Fatalf("split.reset did not restore 0.6: %v", r)
	}
	sendKeys(t, s, "enter")
	if s.Setting("show.layout") != "compact" || strings.Contains(plainFrame(s), "Row detail") {
		t.Fatalf("detail.toggle did not switch to compact layout")
	}
	sendKeys(t, s, "enter")
	if s.Setting("show.layout") != "split" || !strings.Contains(plainFrame(s), "Row detail") {
		t.Fatalf("second detail.toggle did not restore split layout")
	}

	// Move to city column and yank cell and row.
	sendKeys(t, s, "3", "l", "y")
	if s.Register() != "Tokyo" {
		t.Fatalf("yank cell register = %q, want Tokyo", s.Register())
	}
	sendKeys(t, s, "Y")
	if !strings.HasPrefix(s.Register(), "Tokyo,Japan,13960000,") {
		t.Fatalf("yank row register = %q", s.Register())
	}
}

func TestCLIShowColumnsStatsCatalogQuerySmoke(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"show", "testdata/cities.csv", "--where", "country~Japan", "--sort", "population", "--desc", "--limit", "2", "--format", "json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("show exit %d: %s", code, errOut.String())
	}
	var payload struct {
		Total   int              `json:"total"`
		Matched int              `json:"matched"`
		Rows    []map[string]any `json:"rows"`
	}
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("show json: %v\n%s", err, out.String())
	}
	if payload.Total != 10 || payload.Matched != 3 || len(payload.Rows) != 2 || payload.Rows[0]["city"] != "Tokyo" {
		t.Fatalf("unexpected show payload: %+v", payload)
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"columns", "testdata/cities.csv"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "population") {
		t.Fatalf("columns exit %d out=%q err=%q", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"stats", "testdata/cities.csv", "--format", "json"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), `"rows": 10`) {
		t.Fatalf("stats exit %d out=%q err=%q", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"catalog"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), `"csv.row"`) {
		t.Fatalf("catalog exit %d out=%q err=%q", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"query", "--kind", "csv.row", "testdata/cities.csv", "Kyoto"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "Kyoto") {
		t.Fatalf("query exit %d out=%q err=%q", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"--smoke"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "smoke: 6/6 checks passed") {
		t.Fatalf("smoke exit %d out=%q err=%q", code, out.String(), errOut.String())
	}
}
