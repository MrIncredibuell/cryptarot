package interpret

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/spread"
)

func draw(d *deck.Deck, b byte, reversed bool) spread.Draw {
	return spread.Draw{Card: d.Card(b), Reversed: reversed}
}

func TestCrossPositionsHaveTemplates(t *testing.T) {
	s, err := spread.Builtin("cross")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range s.Positions {
		if !HasTemplates(p) {
			t.Errorf("position %q has no templates", p)
		}
	}
}

// TestAllPairsRender renders every pair in every cross position and checks
// that no placeholders are left and each interpretation starts capitalized.
func TestAllPairsRender(t *testing.T) {
	if testing.Short() {
		t.Skip("exhaustive")
	}
	d := deck.Default()
	s, _ := spread.Builtin("cross")
	for _, p := range append(s.Positions, "Unknown Position") {
		for a := range deck.NumCards {
			for b := range deck.NumCards {
				out := Pair(p, draw(d, byte(a), false), draw(d, byte(b), true))
				if strings.ContainsAny(out, "{}") {
					t.Fatalf("%s %x/%x: leftover placeholder: %q", p, a, b, out)
				}
				if r, _ := utf8.DecodeRuneInString(out); !unicode.IsUpper(r) {
					t.Fatalf("%s %x/%x: not capitalized: %q", p, a, b, out)
				}
			}
		}
	}
}

func TestDeterministicAndVaried(t *testing.T) {
	d := deck.Default()
	a, s := draw(d, 0x00, false), draw(d, 0x11, true)
	if Pair("Present", a, s) != Pair("Present", a, s) {
		t.Error("not deterministic")
	}
	seen := map[string]bool{}
	for b := range 32 {
		seen[Pair("Present", draw(d, byte(b), false), s)] = true
	}
	if len(seen) < 10 {
		t.Errorf("only %d distinct interpretations across 32 pairs", len(seen))
	}
}

func TestUsesCorrectMeanings(t *testing.T) {
	d := deck.Default()
	aspect, shadow := draw(d, 0x00, false), draw(d, 0x11, true)
	out := Pair("Present", aspect, shadow)
	hasA := strings.Contains(out, aspect.Upright[0]) || strings.Contains(out, aspect.Upright[1])
	hasS := strings.Contains(out, shadow.Card.Reversed[0]) || strings.Contains(out, shadow.Card.Reversed[1])
	if !hasA || !hasS {
		t.Errorf("interpretation does not use upright aspect + reversed shadow meanings: %q", out)
	}
}

func TestGroupOnlyPairs(t *testing.T) {
	if _, ok := Group(spread.Group{Cards: make([]spread.Draw, 4)}); ok {
		t.Error("quad should not be interpreted")
	}
}

// TestTemplateRules enforces the writing guide: each sentence is complete and
// capitalized, and aspect/shadow sentences only use their own card, so any
// aspect line can be combined with any shadow line.
func TestTemplateRules(t *testing.T) {
	check := func(where, line, forbidden string) {
		if r, _ := utf8.DecodeRuneInString(line); !unicode.IsUpper(r) {
			t.Errorf("%s: should start with a capital: %q", where, line)
		}
		if !strings.HasSuffix(line, ".") {
			t.Errorf("%s: should end with a period: %q", where, line)
		}
		for _, ph := range strings.Fields(forbidden) {
			if strings.Contains(line, ph) {
				t.Errorf("%s: must not use %s: %q", where, ph, line)
			}
		}
	}
	all := map[string]pool{"(fallback)": fallback}
	for name, p := range positions {
		all[name] = p
	}
	for name, p := range all {
		if len(p.Aspect) == 0 {
			t.Errorf("%s: no aspect sentences", name)
		}
		for _, l := range p.Aspect {
			check(name+" aspect", l, "{S} {s} {s^}")
		}
		for _, l := range p.Shadow {
			check(name+" shadow", l, "{A} {a} {a^}")
		}
		for _, l := range p.Whole {
			check(name+" whole", l, "")
		}
	}
	for _, l := range sharedShadow {
		check("shared shadow", l, "{A} {a} {a^}")
	}
}

func TestAvoidsNameAsMeaning(t *testing.T) {
	d := deck.Default()
	peace, _ := d.ByName("Peace") // upright: peace, reconciliation
	for b := range deck.NumCards {
		out := Pair("Self", spread.Draw{Card: peace}, draw(d, byte(b), true))
		if strings.Contains(out, ": peace.") || strings.Contains(out, " peace ") {
			t.Fatalf("used the card's own name as its meaning: %q", out)
		}
	}
}
