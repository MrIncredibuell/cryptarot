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
  shadow   🩰  Dance ↓       clumsiness · missteps

PRESENT
  setting  🕯️  Candle        vigil · hope
  subject  🀄  Dragon Tile   strategy · tradition
  action   🪶  Feather       lightness · eloquence
  shadow   🧪  Vial ↓        contamination · side effects

FUTURE
  setting  ⭐  Star          inspiration · hope
  subject  🛡️  Shield        defense · loyalty
  action   🌙  Moon          intuition · cycles
  shadow   ⛏️  Pickaxe ↓     exhaustion · unearthed trouble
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

### Bespoke pair interpretations

Pairs can also have hand-written interpretations, written per position.
They go in a `.pairs` file next to the deck, e.g.
[`deck/decks/classic.pairs`](deck/decks/classic.pairs) or `my.pairs` beside
`my.deck`, and are loaded automatically. Any pair the file doesn't list is
still generated from the templates.

```
[Outcome]
Sun | Moon | If things continue as they are, this ends in success, out in the open. ...
[*]
King | Storm | A ruler who cannot weather the storm is no ruler at all.
```

Each line under a `[Position]` header applies to that position only. Lines
under `[*]`, or before any header, apply to every position, and
position-specific text takes priority. Cards can be given by name or symbol.
The aspect is upright and the shadow reversed, so `King | Storm` and
`Storm | King` are different pairs. Interpretations can use the template
placeholders `{A}` `{S}` (card names) and `{a}` `{s}` (one of each card's
meanings). The CLI rejects positions that no spread has, so a typo can't be
silently ignored.

The classic deck's pairs are being written a batch at a time; see
[`docs/bespoke-pairs.md`](docs/bespoke-pairs.md) for the plan, writing guide
and the `go run ./tools/pairs` progress tool.

Input is hashed with SHAKE256 to exactly the spread's size. The spread name is
mixed into the hash, so each spread gives an independent reading of the same
input.

## Layout

```
cryptarot.go     Hash + Read: input → SHAKE256 → reading
deck/            deck format, parser and validation
  decks/         built-in deck files (classic.deck, classic.pairs)
codec/           lossless bytes <-> cards
spread/          spreads, groups, roles and reversal
interpret/       written interpretations for card pairs
cmd/cryptarot/   the CLI
cmd/cryptarot-wasm/  WebAssembly bindings for the web page
tools/pairs/     progress tool for bespoke pair interpretations
docs/            plans (bespoke-pairs.md)
web/             the static web page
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
                                 # (a .pairs file beside it is used too)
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

## Web page

[`web/`](web/) is a static page that deals Celtic Cross readings in the
browser, with a "How it works" page (`about.html`). It runs the same Go code
compiled to WebAssembly, so it needs no server, and questions never leave the
browser. The spread picker is hidden until the quad spreads get written
interpretations, but links to other spreads still render.

- **Generate a reading just for me** (on by default) adds the current time to
  the question before hashing, so everyone gets their own reading. Turn it off
  and the page gives the same reading as `cryptarot -spread cross "question"`.
- The URL fragment holds the reading: `#s=<spread>&r=<hex bytes>&q=<question>`.
  The bytes alone determine the cards, so **Share reading only** drops `q` and
  still shows the same reading. Fragments are never sent to the server.

Build it with `./web/build.sh`, which writes `dist/web/`. The wasm is built
with `-tags nopairs`, leaving out the bespoke interpretations to keep the
download small. The page fetches them separately once it's running (as
`classic.pairs.txt`, so hosts serve it compressed) and redraws the reading.
Until they arrive, or if they can't be fetched, readings use the generated
interpretations. To try it locally:

```
./web/build.sh && python3 -m http.server -d dist/web
```

To host it for free on **Cloudflare Pages**, connect the repository and set
the build command to `./web/build.sh`, the output directory to `dist/web`, and
the environment variable `GO_VERSION` to `1.24` or later. Any static host
works, as long as it serves `.wasm` files as `application/wasm`.

## Development

Requires Go 1.24+.

```
go test ./...
```

The `deck` tests validate every built-in deck, so run them after editing a
`.deck` file. Errors report line numbers.

## License

[MIT](LICENSE) © Joseph Buell
