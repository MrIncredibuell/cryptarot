# cryptarot

*crypto + tarot*: turn any input into a tarot-style reading.

Cryptarot hashes its input and encodes the resulting bytes as a spread of
symbolic "cards". Each card is a simple idea (a King, a Storm, a Key) with
several upright and reversed meanings. The same input always gives the same
reading, and the reading is yours to interpret.

```
$ echo "hello world" | cryptarot
⛈️ 🌹 🤴 😈↓
Storm · Rose · King · Devil (reversed)
```

*(Illustrative. The CLI doesn't exist yet.)*

## The deck

A deck has **16 suits × 16 cards = 256 cards**, so every byte maps to exactly
one card: the high nibble picks the suit and the low nibble picks the card.

| Hex | Suit      | Hex | Suit      |
|-----|-----------|-----|-----------|
| 0   | People    | 8   | Alchemy   |
| 1   | Spirits   | 9   | Tools     |
| 2   | Animals   | A   | Treasures |
| 3   | Plants    | B   | Journeys  |
| 4   | Food      | C   | Body      |
| 5   | Buildings | D   | Revelry   |
| 6   | Weather   | E   | Games     |
| 7   | Astrology | F   | Signs     |

Decks are plain-text files in [`deck/decks/`](deck/decks/), so they are easy
to edit or swap out:

```
[People]
🤴 | King | authority, fatherhood | tyranny, absent father
```

Each card line has four `|`-separated columns: symbol, name, upright meanings
and reversed meanings. Meanings are comma-separated, and there must be at
least one of each. **Card order is the encoding**: moving a card changes every
reading that uses it.

Deck guidelines:

- Symbols are single emoji (no ZWJ sequences or skin tones) and look as
  distinct as possible.
- Natural sets (seasons, elements, zodiac, card suits, senses...) are kept
  complete wherever emoji allow.

## Readings

Cards are dealt in **groups** (pairs or quads) that are read together. The
**last card of each group is reversed**. Reversal comes from the card's
position in the group, not from an extra bit, so the byte encoding stays
simple and reversible.

A **spread** names its positions (e.g. past / present / future) and sets how
many bytes are hashed. Short spreads give short readings.

## Layout

```
deck/            deck format, parser and validation
  decks/         built-in deck files (classic.deck)
```

More packages (codec, spreads, CLI) will be added as phase one progresses.

## Development

Requires Go 1.27+.

```
go test ./...
```

The `deck` tests validate every built-in deck, so run them after editing a
`.deck` file. Errors report line numbers.
