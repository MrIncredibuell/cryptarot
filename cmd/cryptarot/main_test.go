package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, stdin string, args ...string) (string, string, int) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errOut)
	return out.String(), errOut.String(), code
}

func TestArgsAndStdinAgree(t *testing.T) {
	fromArgs, _, code := runCLI(t, "", "-short", "hello", "world")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	fromStdin, _, _ := runCLI(t, "hello world\n", "-short")
	if fromArgs != fromStdin {
		t.Errorf("args %q != stdin %q", fromArgs, fromStdin)
	}
	rawStdin, _, _ := runCLI(t, "hello world\n", "-short", "-raw")
	if rawStdin == fromStdin {
		t.Error("-raw should hash the trailing newline")
	}
}

func TestFullReading(t *testing.T) {
	out, _, code := runCLI(t, "", "-spread", "three", "-hex", "hello world")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"Past, Present, Future", "PAST", "PRESENT", "FUTURE", "shadow", "7e1a7d6e650b7fbeef983f15"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestErrors(t *testing.T) {
	if _, errOut, code := runCLI(t, "", "-spread", "nope", "x"); code != 2 || !strings.Contains(errOut, "unknown spread") {
		t.Errorf("bad spread: code %d, %q", code, errOut)
	}
	if _, errOut, code := runCLI(t, "", "-deck", "missing.deck", "x"); code != 1 || errOut == "" {
		t.Errorf("bad deck: code %d, %q", code, errOut)
	}
}

func TestList(t *testing.T) {
	out, _, code := runCLI(t, "", "-list")
	if code != 0 || !strings.Contains(out, "cross") || !strings.Contains(out, "classic") {
		t.Errorf("list: code %d\n%s", code, out)
	}
}

func TestCrossInterpretation(t *testing.T) {
	with, _, _ := runCLI(t, "", "-spread", "cross", "question")
	without, _, _ := runCLI(t, "", "-spread", "cross", "-interpret=false", "question")
	if len(with) <= len(without) {
		t.Errorf("interpretation not added:\n%s", with)
	}
	three, _, _ := runCLI(t, "", "-spread", "three", "question")
	threeOff, _, _ := runCLI(t, "", "-spread", "three", "-interpret=false", "question")
	if three != threeOff {
		t.Error("quad spreads should not have interpretations yet")
	}
}

func TestMarkdownCross(t *testing.T) {
	out, errOut, code := runCLI(t, "", "-format", "markdown", "-spread", "cross", "question")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, want := range []string{"**Celtic Cross**", "|:---:|:---:|:---:|:---:|", "<br>✚<br>", "**10 · Outcome**", "\n> "} {
		if !strings.Contains(out, want) {
			t.Errorf("markdown missing %q:\n%s", want, out)
		}
	}
	if rows := strings.Count(out, "\n|"); rows != 5 { // 4 grid rows + separator
		t.Errorf("grid has %d table lines, want 5:\n%s", rows, out)
	}
}

func TestMarkdownWithoutLayout(t *testing.T) {
	out, _, code := runCLI(t, "", "-format", "markdown", "-spread", "three", "question")
	if code != 0 || strings.Contains(out, "|:---:") || !strings.Contains(out, "**1 · Past**") {
		t.Errorf("code %d:\n%s", code, out)
	}
}

func TestUnknownFormat(t *testing.T) {
	if _, _, code := runCLI(t, "", "-format", "yaml", "x"); code != 2 {
		t.Errorf("code %d", code)
	}
}

// Pair text for a position that never deals pairs would never be shown, so
// the CLI must reject it, whether it's a typo or a quad-only position.
func TestBespokePairPositionUnused(t *testing.T) {
	src, err := os.ReadFile("../../deck/decks/classic.deck")
	if err != nil {
		t.Fatal(err)
	}
	for _, position := range []string{"Outcomes", "Future", "Reading"} {
		t.Run(position, func(t *testing.T) {
			dir := t.TempDir()
			deckPath := filepath.Join(dir, "mine.deck")
			os.WriteFile(deckPath, src, 0o644)
			os.WriteFile(filepath.Join(dir, "mine.pairs"), []byte("["+position+"]\nKing | Storm | unused\n"), 0o644)
			_, errOut, code := runCLI(t, "", "-deck", deckPath, "-spread", "cross", "x")
			want := fmt.Sprintf("no pair spread has the position %q", position)
			if code != 1 || !strings.Contains(errOut, want) {
				t.Errorf("exit %d, stderr %q; want exit 1 and %q", code, errOut, want)
			}
		})
	}
}
