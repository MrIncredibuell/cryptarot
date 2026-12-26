# cryptarot

*crypto + tarot*: turn any input into a tarot-style reading.

Cryptarot hashes its input and encodes the resulting bytes as a spread of
symbolic "cards". Each card is a simple idea (a King, a Storm, a Key) with
several upright and reversed meanings. The same input always gives the same
reading, and the reading is yours to interpret.

> Cryptarot is for fun. The "crypto" is a hash function, not security or
> cryptocurrency, and short readings make poor fingerprints: the 4-card
> `single` spread is only 32 bits.

```
$ cryptarot "will it rain tomorrow?"
Past, Present, Future  (deck: classic)

PAST
  setting  🛖  Hut           simplicity · humility
  subject  🏛️  Temple        tradition · sanctuary
  action   ⚜️  Fleur-de-lis  heraldry · purity
  shadow   🩰  Dance ↓       stumble · out of step
...
```

## Usage

```
go install github.com/MrIncredibuell/cryptarot/cmd/cryptarot@latest

cryptarot "your question"            # hash the arguments
echo "your question" | cryptarot     # or stdin (one trailing newline is trimmed)
cryptarot -spread cross "..."        # choose a spread
cryptarot -short "..."               # symbols only: 🛖🏛️⚜️🩰↓  ...
cryptarot -format markdown "..."     # Markdown, with a diagram for the cross
cryptarot -deck my.deck "..."        # use a custom deck file
cryptarot -list                      # list spreads and decks
```

Other flags: `-hex` prints the hashed bytes, and `-raw` hashes stdin exactly
as given.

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

Each card in a group has a role: **setting, subject, action, shadow** for
quads, or **aspect, shadow** for pairs. The shadow is always the reversed card.

A **spread** names its positions and sets how many bytes are hashed:

| Spread   | Positions                       | Cards        | Bytes |
|----------|---------------------------------|--------------|-------|
| `single` | Reading                         | 1 × 4        | 4     |
| `three`  | Past, Present, Future (default) | 3 × 4        | 12    |
| `cross`  | Celtic Cross                    | 10 × 2       | 20    |

Pair spreads like `cross` also get a short written interpretation for each
position, built from the position and the two cards' meanings. The same pair
in the same position always reads the same way. Turn it off with
`-interpret=false`.

Input is hashed with SHAKE256 to exactly the spread's size. The spread name is
mixed into the hash, so each spread gives an independent reading of the same
input.

## Layout

```
cryptarot.go     Hash + Read: input → SHAKE256 → reading
deck/            deck format, parser and validation
  decks/         built-in deck files (classic.deck)
codec/           lossless bytes <-> cards
spread/          spreads, groups, roles and reversal
interpret/       written interpretations for card pairs
cmd/cryptarot/   the CLI
```

## Pull request readings

Cryptarot is also a GitHub Action that comments a reading of each pull
request's head commit, and updates the comment on every push. This repository
uses it on its own PRs.

To add it to your repository, create `.github/workflows/cryptarot.yml`:

```yaml
name: cryptarot

on:
  pull_request:
    types: [opened, synchronize, reopened]

permissions:
  pull-requests: write

jobs:
  reading:
    # PRs from forks get a read-only token and can't comment.
    if: github.event.pull_request.head.repo.full_name == github.repository
    runs-on: ubuntu-latest
    steps:
      - uses: MrIncredibuell/cryptarot@v0.1.0
```

Options (all optional):

```yaml
      - uses: MrIncredibuell/cryptarot@v0.1.0
        with:
          spread: three          # single, three or cross (default)
          deck: classic          # or a path to a .deck file in your repo*
          github-token: ${{ secrets.MY_TOKEN }}  # default: the workflow token
```

\* To use a custom deck file, add `- uses: actions/checkout@v4` before the
cryptarot step so the file is available.

Notes:

- **No setup or binaries needed.** The action builds cryptarot from the
  version you pin (`@v0.1.0`), which takes a few seconds. For extra supply-chain
  safety, pin a full commit SHA instead of a tag.
- **Readings for PRs from forks.** Use `on: pull_request_target` instead and
  drop the `if:` line. This is safe *with this action alone* because it never
  runs code from the PR. Don't add a step that checks out or runs the PR's
  code in the same job.
- The reading is deterministic: the same commit always gets the same reading.

## Development

Requires Go 1.24+.

```
go test ./...
```

The `deck` tests validate every built-in deck, so run them after editing a
`.deck` file. Errors report line numbers.

## License

[MIT](LICENSE) © Joseph Buell
