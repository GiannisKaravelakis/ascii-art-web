package ascii

import (
	"os"
	"testing"

	transformpkg "ascii-art-web/internal/transform"
)

func TestMain(m *testing.M) {
	// change working directory to repository root so data files are found
	if err := os.Chdir("../../"); err != nil {
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestToASCII_Default(t *testing.T) {
	input := "Hi"
	asciiMap, err := transformpkg.FileRead("")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	expected := transformpkg.TransformChar(input, asciiMap)
	got := ToASCII(input, "")
	if got != expected {
		t.Fatalf("ToASCII(default) mismatch\nGot:\n%s\nExpected:\n%s", got, expected)
	}
}

func TestToASCII_Thinkertoy(t *testing.T) {
	input := "AB"
	asciiMap, err := transformpkg.FileRead("thinkertoy")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	expected := transformpkg.TransformChar(input, asciiMap)
	got := ToASCII(input, "thinkertoy")
	if got != expected {
		t.Fatalf("ToASCII(thinkertoy) mismatch\nGot:\n%s\nExpected:\n%s", got, expected)
	}
}

func TestToASCII_Shadow(t *testing.T) {
	input := "Hi"
	asciiMap, err := transformpkg.FileRead("shadow")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	expected := transformpkg.TransformChar(input, asciiMap)
	got := ToASCII(input, "shadow")
	if got != expected {
		t.Fatalf("ToASCII(shadow) mismatch\nGot:\n%s\nExpected:\n%s", got, expected)
	}
}

func TestToASCII_CRLFHandling(t *testing.T) {
	input := "A\r\nB"
	asciiMap, err := transformpkg.FileRead("")
	if err != nil {
		t.Fatalf("FileRead error: %v", err)
	}
	expected := transformpkg.TransformChar(input, asciiMap)
	got := ToASCII(input, "")
	if got != expected {
		t.Fatalf("ToASCII(CRLF) mismatch\nGot:\n%s\nExpected:\n%s", got, expected)
	}
}
