package cfgedit

import (
	"strings"
	"testing"
)

// A file of unclosed arrays must parse in linear work, not rescan to the end from every line.
func TestParseMelonUnclosedArraysLinear(t *testing.T) {
	const lines = 2000
	text := strings.Repeat("k=[\n", lines)
	before := bracketDepthCalls.Load()
	ParseMelon(text)
	if scans := bracketDepthCalls.Load() - before; scans > 3*lines {
		t.Fatalf("ParseMelon scanned %d lines for %d unclosed arrays, want at most %d", scans, lines, 3*lines)
	}
}

func TestParseMelonArrayStillCloses(t *testing.T) {
	m := ParseMelon("a=[\n1,\n2]\nb=[\n[3],\n]\nc=[1\n")
	if got := len(m.Entries()); got != 3 {
		t.Fatalf("entries = %d, want 3", got)
	}
}
