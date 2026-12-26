package main

import (
	"encoding/hex"
	"testing"

	"github.com/MrIncredibuell/cryptarot"
	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/spread"
)

// The web page must give the same reading as the CLI for the same question.
func TestReadMatchesLibrary(t *testing.T) {
	for _, s := range spread.Builtins() {
		v, err := read("will it rain tomorrow?", s.Name)
		if err != nil {
			t.Fatal(err)
		}
		r, err := cryptarot.Read([]byte("will it rain tomorrow?"), s, deck.Default())
		if err != nil {
			t.Fatal(err)
		}
		if v.Hex != hex.EncodeToString(r.Bytes()) || v.Short != r.Short() {
			t.Errorf("%s: got %s %q, want %x %q", s.Name, v.Hex, v.Short, r.Bytes(), r.Short())
		}
		if len(v.Groups) != len(s.Positions) {
			t.Errorf("%s: %d groups, want %d", s.Name, len(v.Groups), len(s.Positions))
		}
	}
}

// A share link (spread + hex) must rebuild exactly the reading it came from.
func TestLayRoundTrip(t *testing.T) {
	for _, s := range spread.Builtins() {
		want, err := read("hello", s.Name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := lay(want.Hex, s.Name)
		if err != nil {
			t.Fatal(err)
		}
		if got.Short != want.Short {
			t.Errorf("%s: short %q, want %q", s.Name, got.Short, want.Short)
		}
		for i := range want.Groups {
			if got.Groups[i].Interpretation != want.Groups[i].Interpretation {
				t.Errorf("%s/%s: interpretation differs", s.Name, want.Groups[i].Position)
			}
		}
	}
}

func TestInterpretationOnlyForPairs(t *testing.T) {
	v, _ := read("hello", "cross")
	for _, g := range v.Groups {
		if g.Interpretation == "" {
			t.Errorf("cross/%s: missing interpretation", g.Position)
		}
	}
	v, _ = read("hello", "three")
	for _, g := range v.Groups {
		if g.Interpretation != "" {
			t.Errorf("three/%s: unexpected interpretation", g.Position)
		}
	}
}

func TestLayErrors(t *testing.T) {
	for _, tc := range []struct{ hex, spread string }{
		{"zz", "single"},            // not hex
		{"00112233", "three"},       // wrong length
		{"00112233", "nonexistent"}, // unknown spread
	} {
		if _, err := lay(tc.hex, tc.spread); err == nil {
			t.Errorf("lay(%q, %q): want error", tc.hex, tc.spread)
		}
	}
}
