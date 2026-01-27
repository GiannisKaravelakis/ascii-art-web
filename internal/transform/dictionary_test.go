package transform

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	// ensure tests run from repository root so FileRead finds data/*.txt
	if err := os.Chdir("../../"); err != nil {
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestDictionary_ParseTempFile(t *testing.T) {
	// Build a small synthetic ascii definition file for two characters: ' ' and '!'
	contentLines := []string{""}
	// eight lines for space
	for i := 1; i <= 8; i++ {
		contentLines = append(contentLines, "sp"+strconv.Itoa(i))
	}
	// separator line (consumed by the parser as the 9th line)
	contentLines = append(contentLines, "")
	// eight lines for '!'
	for i := 1; i <= 8; i++ {
		contentLines = append(contentLines, "ex"+strconv.Itoa(i))
	}
	content := strings.Join(contentLines, "\n") + "\n"

	tmp, err := os.CreateTemp("", "ascii_test_*.txt")
	if err != nil {
		t.Fatalf("CreateTemp error: %v", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(content); err != nil {
		t.Fatalf("WriteString error: %v", err)
	}
	if err := tmp.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}

	f, err := os.Open(tmp.Name())
	if err != nil {
		t.Fatalf("Open temp file error: %v", err)
	}
	defer f.Close()

	asciiMap, err := Dictionary(f)
	if err != nil {
		t.Fatalf("Dictionary error: %v", err)
	}

	// first character in the internal characters string is space
	spaceRows := asciiMap[' ']
	if len(spaceRows) != 8 {
		t.Fatalf("expected 8 rows for space, got %d", len(spaceRows))
	}
	if spaceRows[0] != "sp1" {
		t.Fatalf("space row 0 mismatch: got %q", spaceRows[0])
	}

	// second character is '!'
	exRows := asciiMap['!']
	if len(exRows) != 8 {
		t.Fatalf("expected 8 rows for '!', got %d", len(exRows))
	}
	if exRows[7] != "ex8" {
		t.Fatalf("'!' row 7 mismatch: got %q", exRows[7])
	}
}

func TestFileRead_LoadsFiles(t *testing.T) {
	// default (standard)
	m, err := FileRead("")
	if err != nil {
		t.Fatalf("FileRead(standard) error: %v", err)
	}
	if rows := m['A']; len(rows) != 8 {
		t.Fatalf("expected 8 rows for 'A' in standard, got %d", len(rows))
	}

	// thinkertoy
	m2, err := FileRead("thinkertoy")
	if err != nil {
		t.Fatalf("FileRead(thinkertoy) error: %v", err)
	}
	if rows := m2['A']; len(rows) != 8 {
		t.Fatalf("expected 8 rows for 'A' in thinkertoy, got %d", len(rows))
	}

	// shadow
	m3, err := FileRead("shadow")
	if err != nil {
		t.Fatalf("FileRead(shadow) error: %v", err)
	}
	if rows := m3['A']; len(rows) != 8 {
		t.Fatalf("expected 8 rows for 'A' in shadow, got %d", len(rows))
	}
}
