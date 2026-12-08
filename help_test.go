package main

import (
	"testing"
)

// The ? window scrolls through ochazuke's native KindScroll motions: j, G,
// ctrl+d, ctrl+e and g g each change what the frame shows.
func TestHelpWindowScrolls(t *testing.T) {
	s := openSession(t, "testdata/cities.csv", 0, true)
	sendKeys(t, s, "?")
	if !s.HasOverlay() || s.Overlay() != "help" {
		t.Fatalf("? did not open help overlay: has=%v overlay=%q", s.HasOverlay(), s.Overlay())
	}
	first := plainFrame(s)
	sendKeys(t, s, "j", "j", "j")
	afterJ := plainFrame(s)
	if afterJ == first {
		t.Fatalf("j j j did not scroll help overlay")
	}
	sendKeys(t, s, "ctrl+d")
	afterHalf := plainFrame(s)
	if afterHalf == afterJ {
		t.Fatalf("ctrl+d did not scroll help overlay")
	}
	sendKeys(t, s, "ctrl+e")
	afterScroll := plainFrame(s)
	if afterScroll == afterHalf {
		t.Fatalf("ctrl+e did not scroll help overlay")
	}
	sendKeys(t, s, "G")
	atEnd := plainFrame(s)
	if atEnd == first {
		t.Fatalf("G did not move help overlay to the end")
	}
	sendKeys(t, s, "g", "g")
	if plainFrame(s) != first {
		t.Fatalf("g g did not return help overlay to the top")
	}
	sendKeys(t, s, "esc")
	if s.HasOverlay() {
		t.Fatalf("esc did not close help overlay")
	}
}
