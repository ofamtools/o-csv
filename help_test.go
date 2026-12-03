package main

import (
	"strings"
	"testing"
)

// The ? window scrolls through the library's standard motions: j, G, ctrl+d,
// ctrl+e and g g each change what the frame shows.
func TestHelpWindowScrolls(t *testing.T) {
	d := openApp(t, "testdata/cities.csv", false, Config{})
	d.keys("?")
	if d.modal() != modalHelp {
		t.Fatal("? did not open help")
	}
	off := func() int { n, _ := modalData(d.sh.State, modalHelp).(int); return n }
	first := d.frame()
	d.keys("j", "j", "j")
	if off() != 3 || d.frame() == first {
		t.Fatalf("j j j: offset %d, frame unchanged=%v", off(), d.frame() == first)
	}
	d.keys("ctrl+d")
	half := off()
	if half <= 3 {
		t.Fatalf("ctrl+d did not scroll: %d", half)
	}
	d.keys("ctrl+e")
	if off() != half+1 {
		t.Fatalf("ctrl+e: %d, want %d", off(), half+1)
	}
	d.keys("G")
	end := d.frame()
	if off() <= half || !strings.Contains(end, "User bindings, theme and settings load from") || strings.Contains(end, "Counts prefix motions") && off() == 0 {
		t.Fatalf("G did not reach the end (offset %d):\n%s", off(), end)
	}
	d.keys("g", "g")
	if off() != 0 || d.frame() != first {
		t.Fatalf("g g did not return to the top (offset %d)", off())
	}
}
