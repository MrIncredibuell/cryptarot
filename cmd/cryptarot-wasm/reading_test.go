package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/MrIncredibuell/cryptarot"
	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/interpret"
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

// The page fetches classic.pairs and passes it to loadPairs; afterwards
// readings must use the bespoke text, matching the CLI.
func TestLoadPairs(t *testing.T) {
	text, err := os.ReadFile("../../deck/decks/classic.pairs")
	if err != nil {
		t.Fatal(err)
	}
	defer func(d *deck.Deck) { current = d }(current)

	if _, err := loadPairs("[Present]\nNoSuchCard | King | nope\n"); err == nil {
		t.Error("loadPairs with a bad card: want error")
	}
	n, err := loadPairs(string(text))
	if err != nil {
		t.Fatal(err)
	}
	want, err := deck.Default().WithPairs(strings.NewReader(string(text)))
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 || n != want.NumPairs() {
		t.Fatalf("loadPairs: %d pairs, want %d", n, want.NumPairs())
	}
	plain, err := deck.Default().WithPairs(strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	cross, err := spread.Builtin("cross")
	if err != nil {
		t.Fatal(err)
	}
	bespoke := 0
	for i := 0; i < 200; i++ {
		q := fmt.Sprint("question ", i)
		r, err := cryptarot.Read([]byte(q), cross, want)
		if err != nil {
			t.Fatal(err)
		}
		v, err := read(q, "cross")
		if err != nil {
			t.Fatal(err)
		}
		for j, g := range r.Groups {
			text, _ := interpret.Group(want, g)
			if got := v.Groups[j].Interpretation; got != text {
				t.Errorf("%q %s: got %q, want %q", q, g.Position, got, text)
			}
			if generated, _ := interpret.Group(plain, g); text != generated {
				bespoke++
			}
		}
	}
	if bespoke == 0 {
		t.Error("no reading used a bespoke interpretation; pick more inputs")
	}
}
