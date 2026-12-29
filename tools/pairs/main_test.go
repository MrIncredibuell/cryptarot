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