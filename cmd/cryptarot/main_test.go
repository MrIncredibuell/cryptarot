package main

import (
	"bytes"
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
