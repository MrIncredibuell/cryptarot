// Package spread lays cards out into readings. A spread has named positions
// (e.g. past, present, future). Each position holds a group of cards that
// are read together, and the last card of each group is reversed.
package spread

import (
	"fmt"
	"strings"

	"github.com/MrIncredibuell/cryptarot/deck"
)

// Spread describes the shape of a reading.
type Spread struct {
	// Name identifies the spread on the command line, e.g. "three".
	Name string
	// Title is a human-readable title, e.g. "Past, Present, Future".
	Title string
	// GroupSize is the number of cards dealt to each position (2-4).
	GroupSize int
	// Positions names each position in the spread, in dealing order.
	Positions []string
}

// Size returns the number of cards (and bytes) the spread consumes.
func (s Spread) Size() int { return s.GroupSize * len(s.Positions) }

// Validate checks that the spread can be laid out.
func (s Spread) Validate() error {
	if s.Name == "" {
		return fmt.Errorf("spread: missing name")
	}
	if Roles(s.GroupSize) == nil {
		return fmt.Errorf("spread %q: group size %d not supported (want 2-4)", s.Name, s.GroupSize)
	}
	if len(s.Positions) == 0 {
		return fmt.Errorf("spread %q: no positions", s.Name)
	}
	return nil
}

// roles gives each card in a group an interpretive role. The final role is
// always the reversed "shadow" card.
var roles = map[int][]string{
	2: {"aspect", "shadow"},
	3: {"setting", "subject", "shadow"},
	4: {"setting", "subject", "action", "shadow"},
}

// Roles returns the role names for a group of the given size, or nil if the
// size is unsupported.
func Roles(groupSize int) []string {
	r, ok := roles[groupSize]
	if !ok {
		return nil
	}
	return append([]string(nil), r...)
}

// Draw is a card as it appears in a reading.
type Draw struct {
	deck.Card
	// Role is the card's role within its group, e.g. "subject" or "shadow".
	Role string
	// Reversed is true for the last card of each group.
	Reversed bool
}

// Meanings returns the meanings that apply to the card as drawn: its
// reversed meanings if reversed, otherwise its upright ones.
func (d Draw) Meanings() []string {
	if d.Reversed {
		return d.Card.Reversed
	}
	return d.Card.Upright
}

// Group is the set of cards dealt to one position.
type Group struct {
	Position string
	Cards    []Draw
}

// Reading is a fully laid-out spread.
type Reading struct {
	Spread Spread
	Deck   string
	Groups []Group
}

// ReversedMark is appended to a reversed card's symbol in short output.
const ReversedMark = "↓"

// Short renders the reading as symbols only: groups are separated by two
// spaces and reversed cards are followed by ReversedMark.
func (r Reading) Short() string {
	parts := make([]string, len(r.Groups))
	for i, g := range r.Groups {
		var b strings.Builder
		for _, c := range g.Cards {
			b.WriteString(c.Symbol)
			if c.Reversed {
				b.WriteString(ReversedMark)
			}
		}
		parts[i] = b.String()
	}
	return strings.Join(parts, "  ")
}

// Bytes returns the bytes the reading encodes, in dealing order.
func (r Reading) Bytes() []byte {
	var out []byte
	for _, g := range r.Groups {
		for _, c := range g.Cards {
			out = append(out, c.Value)
		}
	}
	return out
}

// Lay deals data onto the spread using deck d. len(data) must equal
// s.Size().
func (s Spread) Lay(d *deck.Deck, data []byte) (Reading, error) {
	if err := s.Validate(); err != nil {
		return Reading{}, err
	}
	if len(data) != s.Size() {
		return Reading{}, fmt.Errorf("spread %q needs %d bytes, got %d", s.Name, s.Size(), len(data))
	}
	rs := roles[s.GroupSize]
	r := Reading{Spread: s, Deck: d.Name(), Groups: make([]Group, len(s.Positions))}
	for i, pos := range s.Positions {
		g := Group{Position: pos, Cards: make([]Draw, s.GroupSize)}
		for j := range s.GroupSize {
			g.Cards[j] = Draw{
				Card:     d.Card(data[i*s.GroupSize+j]),
				Role:     rs[j],
				Reversed: j == s.GroupSize-1,
			}
		}
		r.Groups[i] = g
	}
	return r, nil
}
