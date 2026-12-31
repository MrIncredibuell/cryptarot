package spread

import (
	"bytes"
	"strings"
	"testing"

	"github.com/MrIncredibuell/cryptarot/deck"
)

func TestBuiltinsValid(t *testing.T) {
	for _, s := range Builtins() {
		if err := s.Validate(); err != nil {
			t.Error(err)
		}
	}
	if _, err := Builtin(DefaultName); err != nil {
		t.Fatal(err)
	}
	if _, err := Builtin("nope"); err == nil {
		t.Error("expected error for unknown spread")
	}
}

func TestLay(t *testing.T) {
	s, _ := Builtin("three")
	data := []byte{0x00, 0x01, 0x02, 0x11, 0x20, 0x21, 0x22, 0x23, 0xF0, 0xF1, 0xF2, 0xFF}
	r, err := s.Lay(deck.Default(), data)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Groups) != 3 || r.Groups[0].Position != "Past" {
		t.Fatalf("groups = %+v", r.Groups)
	}
	for _, g := range r.Groups {
		for j, c := range g.Cards {
			last := j == len(g.Cards)-1
			if c.Reversed != last {
				t.Errorf("%s card %d reversed=%v", g.Position, j, c.Reversed)
			}
			if last && c.Role != "shadow" {
				t.Errorf("last role = %q", c.Role)
			}
		}
	}
	devil := r.Groups[0].Cards[3]
	if devil.Name != "Devil" || devil.Meanings()[0] != devil.Card.Reversed[0] {
		t.Errorf("reversed card = %+v", devil)
	}
	if king := r.Groups[0].Cards[0]; king.Meanings()[0] != king.Card.Upright[0] {
		t.Errorf("upright meanings wrong: %+v", king)
	}
	if !bytes.Equal(r.Bytes(), data) {
		t.Errorf("Bytes() = %x", r.Bytes())
	}
	short := r.Short()
	if strings.Count(short, ReversedMark) != 3 || strings.Count(short, "  ") != 2 {
		t.Errorf("Short() = %q", short)
	}
}

func TestLayWrongSize(t *testing.T) {
	s, _ := Builtin("single")
	if _, err := s.Lay(deck.Default(), []byte{1, 2, 3}); err == nil {
		t.Error("expected size error")
	}
}

func TestValidateGroupSize(t *testing.T) {
	for _, n := range []int{0, 1, 5} {
		s := Spread{Name: "x", GroupSize: n, Positions: []string{"a"}}
		if s.Validate() == nil {
			t.Errorf("group size %d accepted", n)
		}
	}
}

// TestBuiltinPairPositions checks that the built-in decks' bespoke pair
// interpretations only name positions that a spread has.
func TestBuiltinPairPositions(t *testing.T) {
	for _, name := range deck.BuiltinNames() {
		d, err := deck.Builtin(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range d.PairPositions() {
			if !HasPairPosition(p) {
				t.Errorf("%s.pairs: no pair spread has position %q", name, p)
			}
		}
	}
}

func TestHasPairPosition(t *testing.T) {
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"Outcome", true},
		{"hopes & fears", true}, // case is ignored
		{"Past", true},          // in both cross (pairs) and three (quads)
		{"Outcomes", false},     // no such position
		{"Future", false},       // only in three, which deals quads
		{"Reading", false},      // only in single, which deals quads
	} {
		if got := HasPairPosition(tc.name); got != tc.want {
			t.Errorf("HasPairPosition(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}
