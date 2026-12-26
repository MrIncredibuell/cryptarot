// Package codec converts between bytes and cards. Each byte is exactly one
// card, so encoding is lossless and Decode(Encode(b)) == b.
package codec

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/MrIncredibuell/cryptarot/deck"
)

// Encode maps each byte of data to its card in d.
func Encode(d *deck.Deck, data []byte) []deck.Card {
	cards := make([]deck.Card, len(data))
	for i, b := range data {
		cards[i] = d.Card(b)
	}
	return cards
}

// Symbols renders cards as a string of their symbols, with no separators.
func Symbols(cards []deck.Card) string {
	var b strings.Builder
	for _, c := range cards {
		b.WriteString(c.Symbol)
	}
	return b.String()
}

// Decode parses a string of card symbols back into bytes. Whitespace between
// symbols is ignored, as is the U+FE0F variation selector.
func Decode(d *deck.Deck, s string) ([]byte, error) {
	var out []byte
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return nil, fmt.Errorf("codec: invalid UTF-8 at byte %d", i)
		}
		pos := i
		i += size
		if unicode.IsSpace(r) || r == '️' {
			continue
		}
		c, ok := d.BySymbol(string(r))
		if !ok {
			return nil, fmt.Errorf("codec: %q at byte %d is not a card in deck %q", r, pos, d.Name())
		}
		out = append(out, c.Value)
	}
	return out, nil
}
