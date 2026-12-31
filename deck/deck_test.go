package deck

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestBuiltinDecksAreValid(t *testing.T) {
	names := BuiltinNames()
	if len(names) == 0 {
		t.Fatal("no built-in decks embedded")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			d, err := Builtin(name)
			if err != nil {
				t.Fatalf("invalid deck:\n%v", err)
			}
			for i := range NumCards {
				c := d.Card(byte(i))
				if c.Value != byte(i) {
					t.Errorf("card %d has value %d", i, c.Value)
				}
				if got, ok := d.BySymbol(c.Symbol); !ok || got.Value != c.Value {
					t.Errorf("BySymbol(%q) did not round-trip", c.Symbol)
				}
				if got, ok := d.ByName(c.Name); !ok || got.Value != c.Value {
					t.Errorf("ByName(%q) did not round-trip", c.Name)
				}
			}
		})
	}
}

func TestDefault(t *testing.T) {
	d := Default()
	if d.Name() != DefaultName {
		t.Errorf("Name() = %q", d.Name())
	}
	king := d.Card(0x00)
	if king.Name != "King" || king.Suit != "People" || king.SuitIndex() != 0 || king.Rank() != 0 {
		t.Errorf("card 0x00 = %+v", king)
	}
	if len(king.Upright) < 1 || len(king.Reversed) < 1 {
		t.Errorf("King missing meanings: %+v", king)
	}
	if got := d.Suits(); len(got) != NumSuits || got[0xF] != "Signs" {
		t.Errorf("Suits() = %v", got)
	}
}

func TestBySymbolIgnoresVariationSelector(t *testing.T) {
	d := Default()
	with, ok1 := d.BySymbol("🗡️")
	without, ok2 := d.BySymbol("🗡")
	if !ok1 || !ok2 || with.Value != without.Value {
		t.Errorf("lookup with/without U+FE0F differ: %v %v", with, without)
	}
}

// validDeck builds a syntactically valid deck using private-use code points.
func validDeck(mutate func(suit, card int, line string) string) string {
	var b strings.Builder
	for s := range NumSuits {
		fmt.Fprintf(&b, "[Suit %d]\n", s)
		for c := range CardsPerSuit {
			line := fmt.Sprintf("%c | Card %d-%d | up | down", rune(0x1F300+s*CardsPerSuit+c), s, c)
			if mutate != nil {
				line = mutate(s, c, line)
			}
			if line != "" {
				b.WriteString(line + "\n")
			}
		}
	}
	return b.String()
}

func TestParseValid(t *testing.T) {
	if _, err := Parse("test", strings.NewReader(validDeck(nil))); err != nil {
		t.Fatal(err)
	}
}

// Some Windows editors start UTF-8 files with a byte order mark.
func TestParseIgnoresByteOrderMark(t *testing.T) {
	d, err := Parse("test", strings.NewReader("\ufeff"+validDeck(nil)))
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Suits()[0]; got != "Suit 0" {
		t.Errorf("first suit = %q, want %q", got, "Suit 0")
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wantIn string
	}{
		{"too few suits", "[Only]\n", "deck has 1 suits"},
		{"card before suit", "🌀 | X | a | b\n" + validDeck(nil), "before any [Suit]"},
		{"missing card", validDeck(func(s, c int, l string) string {
			if s == 3 && c == 0 {
				return ""
			}
			return l
		}), `suit "Suit 3" has 15 cards`},
		{"extra card", validDeck(func(s, c int, l string) string {
			if s == 0 && c == 0 {
				return l + "\n🦠 | Extra | a | b"
			}
			return l
		}), `has 17 cards`},
		{"duplicate symbol", validDeck(func(s, c int, l string) string {
			if s == 1 && c == 1 {
				return "🌀 | Dupe | a | b"
			}
			return l
		}), "duplicate symbol"},
		{"duplicate name", validDeck(func(s, c int, l string) string {
			if s == 1 && c == 1 {
				return "🦠 | card 0-0 | a | b"
			}
			return l
		}), "duplicate card name"},
		{"ZWJ sequence", validDeck(func(s, c int, l string) string {
			if s == 0 && c == 0 {
				return "🧑‍⚕️ | Doctor | a | b"
			}
			return l
		}), "single emoji code point"},
		{"skin tone", validDeck(func(s, c int, l string) string {
			if s == 0 && c == 0 {
				return "✋🏽 | Hand | a | b"
			}
			return l
		}), "single emoji code point"},
		{"letter symbol", validDeck(func(s, c int, l string) string {
			if s == 0 && c == 0 {
				return "K | King | a | b"
			}
			return l
		}), "must be an emoji"},
		{"missing reversed", validDeck(func(s, c int, l string) string {
			if s == 0 && c == 0 {
				return "🦠 | Germ | a |"
			}
			return l
		}), "reversed meanings: at least one"},
		{"stray comma", validDeck(func(s, c int, l string) string {
			if s == 0 && c == 0 {
				return "🦠 | Germ | a, | b"
			}
			return l
		}), "stray comma"},
		{"wrong field count", validDeck(func(s, c int, l string) string {
			if s == 0 && c == 0 {
				return "🦠 | Germ | a"
			}
			return l
		}), "expected 4"},
		{"duplicate suit", strings.Replace(validDeck(nil), "[Suit 1]", "[Suit 0]", 1), "duplicate suit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse("test", strings.NewReader(tt.input))
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantIn) {
				t.Errorf("error %q does not contain %q", err, tt.wantIn)
			}
		})
	}
}

func TestParseErrorHasLineNumber(t *testing.T) {
	input := validDeck(func(s, c int, l string) string {
		if s == 0 && c == 2 {
			return "K | Bad | a | b"
		}
		return l
	})
	_, err := Parse("test", strings.NewReader(input))
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Line != 4 {
		t.Fatalf("want ParseError on line 4, got %v", err)
	}
}

func TestComments(t *testing.T) {
	input := "# header comment\n" + strings.Replace(validDeck(nil), "[Suit 0]", "[Suit 0]   # 0x0_", 1)
	d, err := Parse("test", strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if d.Suits()[0] != "Suit 0" {
		t.Errorf("trailing comment not stripped: %q", d.Suits()[0])
	}
}
