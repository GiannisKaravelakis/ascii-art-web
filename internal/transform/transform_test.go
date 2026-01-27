package transform

import (
	"strings"
	"testing"
)

func TestTransformChar_SingleLine(t *testing.T) {
	asciiMap, err := FileRead("")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	input := "Hi"
	output := TransformChar(input, asciiMap)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 6 {
		t.Fatalf("expected 6 lines, got %d", len(lines))
	}
	// Check that output is not empty and has content
	if len(output) == 0 {
		t.Fatal("output is empty")
	}
}

func TestTransformChar_MultiLine(t *testing.T) {
	asciiMap, err := FileRead("")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	input := "H\ni"
	output := TransformChar(input, asciiMap)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	t.Logf("len(lines): %d", len(lines))
	if len(lines) != 14 {
		t.Fatalf("expected 14 lines, got %d", len(lines))
	}
}

func TestTransformChar_CRLF(t *testing.T) {
	asciiMap, err := FileRead("")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	input := "H\r\ni"
	output := TransformChar(input, asciiMap)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 14 {
		t.Fatalf("expected 14 lines for CRLF input, got %d", len(lines))
	}
}

func TestTransformChar_UnknownChar(t *testing.T) {
	asciiMap, err := FileRead("")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	input := "H\x00i" // \x00 is null, not in asciiMap
	output := TransformChar(input, asciiMap)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) != 6 { // only H and i, \x00 skipped
		t.Fatalf("expected 6 lines (skipping unknown), got %d", len(lines))
	}
}

func TestTransformChar_Empty(t *testing.T) {
	asciiMap, err := FileRead("")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	input := ""
	output := TransformChar(input, asciiMap)
	if output != "\n" { // empty input should produce one newline
		t.Fatalf("expected '\\n', got %q", output)
	}
}
