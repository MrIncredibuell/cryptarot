package deck

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWithPairs(t *testing.T) {
	d := Default()
	src := `# comment
King | Storm | Any position.   # trailing comment
[outcome]
🤴 | ⛈️ | Only the outcome.
[ Hopes & Fears ]
Sun | Moon | Hopeful.
[*]
Moon | Sun | Any again.
`
	p, err := d.WithPairs(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	king, _ := d.ByName("King")
	storm, _ := d.ByName("Storm")
	sun, _ := d.ByName("Sun")
	moon, _ := d.ByName("Moon")

	tests := []struct {
		position     string
		aspect, shad byte
		want         string
		ok           bool
	}{
		{"Present", king.Value, storm.Value, "Any position.", true},
		{"Outcome", king.Value, storm.Value, "Only the outcome.", true},
		{"Hopes & Fears", sun.Value, moon.Value, "Hopeful.", true},
		{"Present", sun.Value, moon.Value, "", false},
		{"Present", storm.Value, king.Value, "", false}, // order matters
	}
	for _, tt := range tests {
		got, ok := p.PairText(tt.position, tt.aspect, tt.shad)
		if got != tt.want || ok != tt.ok {
			t.Errorf("PairText(%q, %x, %x) = %q, %v; want %q, %v", tt.position, tt.aspect, tt.shad, got, ok, tt.want, tt.ok)
		}
	}
	if got, ok := p.PairText("Past", moon.Value, sun.Value); !ok || got != "Any again." {
		t.Errorf("[*] section: got %q, %v", got, ok)
	}
	if p.NumPairs() != 4 {
		t.Errorf("NumPairs() = %d", p.NumPairs())
	}
	if got := p.PairPositions(); len(got) != 2 || got[0] != "Hopes & Fears" || got[1] != "outcome" {
		t.Errorf("PairPositions() = %q", got)
	}
	if _, ok := d.PairText("Present", king.Value, storm.Value); ok {
		t.Error("WithPairs modified the original deck")
	}
	var nilDeck *Deck
	if _, ok := nilDeck.PairText("Present", 0, 0); ok {
		t.Error("nil deck has pair text")
	}
}

// Some Windows editors start UTF-8 files with a byte order mark.
func TestWithPairsIgnoresByteOrderMark(t *testing.T) {
	src := "\ufeff[Outcome]\nKing | Storm | Only the outcome.\n"
	d, err := Default().WithPairs(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := d.PairPositions(); len(got) != 1 || got[0] != "Outcome" {
		t.Errorf("PairPositions() = %q, want [\"Outcome\"]", got)
	}
}

func TestWithPairsErrors(t *testing.T) {
	src := `King | Storm
Kong | Storm | unknown aspect
King | Strom | unknown shadow
King | Storm |
[]
King | Storm | first
King | Storm | duplicate
[Outcome
[Outcome]
King | Storm | position-specific is a different key
`
	_, err := Default().WithPairs(strings.NewReader(src))
	if err == nil {
		t.Fatal("expected errors")
	}
	for _, want := range []string{
		"classic.pairs: line 1: expected 3",
		"line 2: unknown aspect card \"Kong\"",
		"line 3: unknown shadow card \"Strom\"",
		"line 4: empty interpretation",
		"line 5: empty section name",
		"line 8: malformed section header",
		"line 7: duplicate interpretation for King / Storm (first on line 6)",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("errors missing %q:\n%v", want, err)
		}
	}
	if strings.Contains(err.Error(), "line 10") {
		t.Errorf("line 10 should be valid:\n%v", err)
	}
	var pe *ParseError
	if !errors.As(err, &pe) || pe.File != "classic.pairs" {
		t.Errorf("want *ParseError with File, got %#v", pe)
	}
}

func TestLoadReadsSiblingPairs(t *testing.T) {
	dir := t.TempDir()
	deckPath := filepath.Join(dir, "mine.deck")
	if err := os.WriteFile(deckPath, []byte(validDeck(nil)), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := Load(deckPath)
	if err != nil {
		t.Fatal(err)
	}
	if d.NumPairs() != 0 {
		t.Errorf("no pairs file, but NumPairs() = %d", d.NumPairs())
	}

	pairs := "Card 0-0 | Card 1-1 | Bespoke.\n"
	if err := os.WriteFile(filepath.Join(dir, "mine.pairs"), []byte(pairs), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err = Load(deckPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := d.PairText("Present", 0x00, 0x11); !ok || got != "Bespoke." {
		t.Errorf("PairText = %q, %v", got, ok)
	}

	if err := os.WriteFile(filepath.Join(dir, "mine.pairs"), []byte("Nope | Card 1-1 | x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(deckPath); err == nil || !strings.Contains(err.Error(), "mine.pairs: line 1") {
		t.Errorf("want pairs error, got %v", err)
	}
}
