package formats

import (
	"ofam.dev/o-csv/subsystems/values"
	"strings"
	"testing"
)

func TestDelimitedRaggedBOMAndRoundTrip(t *testing.T) {
	format := values.NewFormat("csv", 0, true, nil)
	data, err := DecodeDelimited([]byte("\ufeffa,b\n1,\"two, too\"\n3\n4,5,6\n"), format)
	if err != nil {
		t.Fatal(err)
	}
	if data.ItemCount() != 3 || data.Columns().ItemCount() != 3 {
		t.Fatal("ragged dimensions")
	}
	p, _ := data.Columns().At(2)
	if p.Label() != "C" {
		t.Fatal(p.Label())
	}
	cell, _ := data.Cell(values.NewRowID("1"), values.NewColumnID(p.ID()))
	if cell.Text() != "" {
		t.Fatal("padding")
	}
	encoded, err := EncodeDelimited(data, format)
	if err != nil {
		t.Fatal(err)
	}
	round, err := DecodeDelimited(encoded, format)
	if err != nil || round.ItemCount() != 3 {
		t.Fatal("round trip", err)
	}
}
func TestDetectionBlankAndCollision(t *testing.T) {
	if DetectDelim([]byte("a;b;c\n\"x,y,z,w\";2;3\n4;5;6\n")) != ';' {
		t.Fatal("quoted delimiter")
	}
	format := values.NewFormat("csv", ',', true, nil)
	data, err := DecodeDelimited([]byte("name\n\"\"\n"), format)
	if err != nil {
		t.Fatal(err)
	}
	out, err := EncodeDelimited(data, format)
	if err != nil || string(out) != "name\n\"\"\n" {
		t.Fatalf("blank round trip %q %v", out, err)
	}
	data, err = DecodeDelimited([]byte("row,row,column:0\na,b,c\n"), format)
	if err != nil {
		t.Fatal(err)
	}
	json, err := EncodeJSON(data, format)
	if err != nil || !strings.Contains(string(json), `"b"`) || !strings.Contains(string(json), `"c"`) {
		t.Fatalf("collision lost cells: %s %v", json, err)
	}
}
