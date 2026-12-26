package interpret

import (
	"fmt"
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
				out := Pair(d, p, draw(d, byte(a), false), draw(d, byte(b), true))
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
	if Pair(d, "Present", a, s) != Pair(d, "Present", a, s) {
		t.Error("not deterministic")
	}
	seen := map[string]bool{}
	for b := range 32 {
		seen[Pair(d, "Present", draw(d, byte(b), false), s)] = true
	}
	if len(seen) < 10 {
		t.Errorf("only %d distinct interpretations across 32 pairs", len(seen))
	}
}

func TestUsesCorrectMeanings(t *testing.T) {
	d := deck.Default()
	aspect, shadow := draw(d, 0x00, false), draw(d, 0x11, true)
	out := Pair(d, "Present", aspect, shadow)
	hasA := strings.Contains(out, aspect.Upright[0]) || strings.Contains(out, aspect.Upright[1])
	hasS := strings.Contains(out, shadow.Card.Reversed[0]) || strings.Contains(out, shadow.Card.Reversed[1])
	if !hasA || !hasS {
		t.Errorf("interpretation does not use upright aspect + reversed shadow meanings: %q", out)
	}
}

func TestGroupOnlyPairs(t *testing.T) {
	if _, ok := Group(nil, spread.Group{Cards: make([]spread.Draw, 4)}); ok {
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
		out := Pair(nil, "Self", spread.Draw{Card: peace}, draw(d, byte(b), true)) // generated text only
		if strings.Contains(out, ": peace.") || strings.Contains(out, " peace ") {
			t.Fatalf("used the card's own name as its meaning: %q", out)
		}
	}
}

func TestBespokePairs(t *testing.T) {
	d, err := deck.Default().WithPairs(strings.NewReader(
		"King | Storm | The {A} and the {S}: {a^} meets {s}.\n" +
			"[Outcome]\nKing | Storm | Written for the outcome.\n"))
	if err != nil {
		t.Fatal(err)
	}
	king, _ := d.ByName("King")
	storm, _ := d.ByName("Storm")
	a, s := spread.Draw{Card: king}, spread.Draw{Card: storm, Reversed: true}

	got := Pair(d, "Present", a, s)
	if !strings.HasPrefix(got, "The King and the Storm: ") || strings.ContainsAny(got, "{}") {
		t.Errorf("any-position bespoke text not used or not filled in: %q", got)
	}
	if got := Pair(d, "Outcome", a, s); got != "Written for the outcome." {
		t.Errorf("position-specific bespoke text not used: %q", got)
	}
	// Other pairs, and decks without bespoke text, are generated as before.
	other := draw(d, 0x05, true)
	if Pair(d, "Present", a, other) != Pair(nil, "Present", a, other) {
		t.Error("bespoke deck changed an unlisted pair")
	}
	if Pair(deck.Default(), "Present", a, s) != Pair(nil, "Present", a, s) {
		t.Error("deck without bespoke text differs from nil deck")
	}
}

// TestBuiltinBespokeText checks the built-in decks' bespoke interpretations
// the same way as the templates: complete, capitalized sentences with no
// leftover placeholders.
func TestBuiltinBespokeText(t *testing.T) {
	s, _ := spread.Builtin("cross")
	for _, name := range deck.BuiltinNames() {
		d, err := deck.Builtin(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range s.Positions {
			for a := range deck.NumCards {
				for b := range deck.NumCards {
					if _, ok := d.PairText(p, byte(a), byte(b)); !ok {
						continue
					}
					out := Pair(d, p, draw(d, byte(a), false), draw(d, byte(b), true))
					where := fmt.Sprintf("%s.pairs [%s] %s / %s", name, p, d.Card(byte(a)).Name, d.Card(byte(b)).Name)
					if strings.ContainsAny(out, "{}") {
						t.Errorf("%s: leftover placeholder: %q", where, out)
					}
					if r, _ := utf8.DecodeRuneInString(out); !unicode.IsUpper(r) {
						t.Errorf("%s: should start with a capital: %q", where, out)
					}
					if !strings.HasSuffix(out, ".") && !strings.HasSuffix(out, "?") && !strings.HasSuffix(out, "!") {
						t.Errorf("%s: should end a sentence: %q", where, out)
					}
				}
			}
		}
	}
}
