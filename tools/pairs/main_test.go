package main

import (
	"bytes"
	"strings"
	"testing"
)

// Asking for help is not an error, so it must exit 0 like the main CLI.
func TestHelpExitsZero(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-h"}, &out, &errOut); code != 0 {
		t.Errorf("exit code %d, want 0", code)
	}
}

// A negative -next used to print every missing pair instead of failing.
func TestNegativeNext(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-next", "-5", "-position", "Outcome"}, &out, &errOut)
	if code != 2 {
		t.Errorf("exit code %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "-next") {
		t.Errorf("error doesn't mention -next: %q", errOut.String())
	}
}

// -next must print exactly as many blank pairs as requested. The "all" tier
// is used because it is far too large to run out of missing pairs.
func TestNextPrintsRequestedCount(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-next", "3", "-position", "Outcome", "-tier", "all"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit code %d, want 0: %s", code, errOut.String())
	}
	got := 0
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasSuffix(line, "|") {
			got++
		}
	}
	if got != 3 {
		t.Errorf("got %d blank pairs, want 3:\n%s", got, out.String())
	}
}
