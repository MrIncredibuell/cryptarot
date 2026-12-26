// Package deck defines cryptarot decks: 16 suits of 16 cards, one card per
// byte value. Decks are loaded from a simple, hand-editable text format; see
// decks/classic.deck for the format description.
package deck

import (
	"fmt"
	"strings"
)

const (
	// NumSuits is the number of suits in a deck.
	NumSuits = 16
	// CardsPerSuit is the number of cards in each suit.
	CardsPerSuit = 16
	// NumCards is the total number of cards in a deck (one per byte value).
	NumCards = NumSuits * CardsPerSuit
)

// variationSelector16 (U+FE0F) requests emoji presentation. Decks may include
// it after a symbol; it is ignored when comparing symbols.
const variationSelector16 = '️'

// Card is a single card in a deck.
type Card struct {
	// Value is the byte this card encodes: suit index<<4 | card index.
	Value byte
	// Symbol is the emoji as written in the deck file.
	Symbol string
	// Name is the card's human-readable name, e.g. "King".
	Name string
	// Suit is the name of the suit the card belongs to.
	Suit string
	// Upright lists the card's upright meanings (at least one).
	Upright []string
	// Reversed lists the card's reversed meanings (at least one).
	Reversed []string
}

// SuitIndex returns the card's suit index (the high nibble of its value).
func (c Card) SuitIndex() int { return int(c.Value >> 4) }

// Rank returns the card's index within its suit (the low nibble of its value).
func (c Card) Rank() int { return int(c.Value & 0x0F) }

func (c Card) String() string { return c.Symbol + " " + c.Name }

// Deck is a complete, validated set of 256 cards.
type Deck struct {
	name     string
	suits    [NumSuits]string
	cards    [NumCards]Card
	bySymbol map[string]byte
	byName   map[string]byte

	pairs         map[pairKey]string // bespoke interpretations; see pairs.go
	pairPositions map[string]string  // normalized -> as written
}

// Name returns the deck's name.
func (d *Deck) Name() string { return d.name }

// Card returns the card encoding byte b.
func (d *Deck) Card(b byte) Card { return d.cards[b] }

// Cards returns all 256 cards in byte order.
func (d *Deck) Cards() []Card {
	out := make([]Card, NumCards)
	copy(out, d.cards[:])
	return out
}

// Suits returns the suit names in index order.
func (d *Deck) Suits() []string {
	out := make([]string, NumSuits)
	copy(out, d.suits[:])
	return out
}

// Suit returns the cards of suit i (0-15) in rank order.
func (d *Deck) Suit(i int) ([]Card, error) {
	if i < 0 || i >= NumSuits {
		return nil, fmt.Errorf("deck: suit index %d out of range", i)
	}
	out := make([]Card, CardsPerSuit)
	copy(out, d.cards[i*CardsPerSuit:(i+1)*CardsPerSuit])
	return out, nil
}

// BySymbol looks up a card by its emoji. A trailing U+FE0F is ignored, so
// "🗡" and "🗡️" find the same card.
func (d *Deck) BySymbol(symbol string) (Card, bool) {
	b, ok := d.bySymbol[normalizeSymbol(symbol)]
	if !ok {
		return Card{}, false
	}
	return d.cards[b], true
}

// ByName looks up a card by name, case-insensitively.
func (d *Deck) ByName(name string) (Card, bool) {
	b, ok := d.byName[normalizeName(name)]
	if !ok {
		return Card{}, false
	}
	return d.cards[b], true
}

func normalizeSymbol(s string) string {
	return strings.TrimRight(strings.TrimSpace(s), string(variationSelector16))
}

func normalizeName(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
