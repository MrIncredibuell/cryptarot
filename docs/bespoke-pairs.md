# Plan: bespoke pair interpretations

Goal: replace generated pair interpretations with hand-written ones, a batch
at a time, in separate PRs whenever there's time. Every batch is a complete
improvement by itself. Pairs that haven't been written yet keep using the
templates, so there's never a half-finished state.

Interpretations are written **per position**, so each one fits its place in
the Celtic Cross ("Soon…", "You fear…", "In the end…").

## Scale

| Tier    | What                           | Per position | All 10 positions |
|---------|--------------------------------|-------------:|-----------------:|
| curated | hand-picked notable pairs      |       varies |           varies |
| `self`  | a card paired with itself      |          256 |            2,560 |
| `suit`  | both cards from the same suit  |        4,096 |           40,960 |
| `all`   | every pair                     |       65,536 |          655,360 |

Each tier includes the ones above it. Each pair is equally likely to come up,
so the tiers are ordered by how much they reward writing by hand, not by
frequency. `self` pairs (King over a reversed King) and same-suit pairs read
like one story, while cross-suit pairs are where the templates already do
fine.

**Realistic target: `self` and `suit`**, about 41k lines and 6 MB. Treat
`all` as open-ended: write cross-suit pairs only when they're memorable.

## Workflow for one PR

1. See where things stand:

   ```
   go run ./tools/pairs
   ```

2. Get the next batch for a position. It prints a `[Position]` section with
   each missing pair, both cards' meanings as comments, and a blank
   interpretation to fill in:

   ```
   go run ./tools/pairs -next 50 -position Outcome -tier self
   ```

3. Paste it into the matching `[Position]` section of
   `deck/decks/classic.pairs`, keeping one section per position. Write each
   interpretation. Blank lines fail to parse, so nothing half-done can be
   committed.

4. Check:

   ```
   go test ./...
   go run ./cmd/cryptarot -spread cross "some question"
   ```

   The tests check that each line parses, names real cards, isn't a
   duplicate, and renders as complete, capitalized sentences.

A comfortable batch is 25 to 100 interpretations. Batching by **aspect card
within one position** (which is what `-next` gives you) keeps the voice
consistent.

### Writing a batch with Claude

When you have credits to spare, ask Claude Code something like:

> Write the next 100 Hopes & Fears pairs in the self tier for
> deck/decks/classic.pairs, following docs/bespoke-pairs.md. Use
> `go run ./tools/pairs -next 100 -position "Hopes & Fears" -tier self` to
> get the list, then run the tests.

Review the batch before merging: it's your deck's voice.

## Writing guide

- **One or two sentences**, about 25 to 45 words. Address the reader as
  "you".
- **Use both cards.** The aspect (first card) is upright, and the shadow
  (second card) is reversed: use its reversed meanings and call it "the
  reversed X" at least once.
- **Fit the position.** Use the position's tense and angle:

  | Position      | Angle                                   |
  |---------------|-----------------------------------------|
  | Present       | what's happening now, the heart of it   |
  | Challenge     | what crosses you, and how it goes wrong |
  | Foundation    | the root, often old or buried           |
  | Past          | the recent past and what it left        |
  | Potential     | the best outcome, and its price         |
  | Near Future   | what's coming soon                      |
  | Self          | you, your strengths and blind spots     |
  | Environment   | the people and forces around you        |
  | Hopes & Fears | what you want and what you dread        |
  | Outcome       | where this leads, and the last hurdle   |

- **Say something the templates can't**: how the two cards connect. "Your
  will is burning hot … passion with no outlet for emotion will boil over"
  beats "Fire, but also flood."
- Meanings can be paraphrased; you don't have to quote them. Placeholders
  (`{a}`, `{s}`, …) work, but fixed text usually reads better.
- Don't use ` #` inside an interpretation; it starts a comment.
- Vary the sentence shape. In long same-suit runs it's easy to fall into
  one template ("X is with you. Someone is [shadow], or [shadow];
  [advice]"). Lead with the image, the other person, the advice or a
  question instead, and don't always name both shadow meanings. Check
  each group of 8 lines; more than 2 in the same shape is too many.
  Each position has its own easy template. For Challenge it's "[upright]
  crosses you / is the obstacle. The reversed [card] is how it goes
  wrong: …"; describe the failure in its own words rather than naming
  "the reversed X", and open with something other than "crosses you".

## Checkpoints

- **File size.** `classic.pairs` is embedded in the CLI. The web page's
  wasm is built without it (`-tags nopairs`) and fetches it separately, so
  the page is usable before the pairs arrive. At about 1 MB (287 KB
  gzipped) the file is cheap; if a full tier for every position (about
  6 MB) makes the fetch slow, split it per position and fetch only the
  positions a spread uses.
- **Variety.** Once a pair has bespoke text, it always reads the same way in
  that position. If that gets stale, allow several alternatives per pair and
  let the hash choose between them.

## Progress log

Use `go run ./tools/pairs` for live numbers. This log only records what
each batch covered.

| Batch | Covers                                                                    | Lines |
|-------|---------------------------------------------------------------------------|------:|
| 1     | curated: Sun/Moon, King/Queen, Hero/Villain, Fire/Water, Spring/Winter, Rose/Wilted Rose, Key/Chest, Door/Wall, Angel/Devil, Fool/Death, all positions | 100 |
| 2     | self tier, Present: People through Astrology (0x00–0x7F) | 128 |
| 3     | self tier, Present: Alchemy through Signs (0x80–0xFF) | 128 |
| 4     | self tier, Challenge: People through Astrology (0x00–0x7F) | 128 |
| 5     | self tier, Challenge: Alchemy through Signs (0x80–0xFF) | 128 |
| 6     | self tier, Foundation: People through Astrology (0x00–0x7F) | 128 |
| 7     | self tier, Foundation: Alchemy through Signs (0x80–0xFF) | 128 |
| 8     | self tier, Past: People through Astrology (0x00–0x7F) | 128 |
| 9     | self tier, Past: Alchemy through Signs (0x80–0xFF) | 128 |
| 10     | self tier, Potential: People through Astrology (0x00–0x7F) | 128 |
| 11     | self tier, Potential: Alchemy through Signs (0x80–0xFF) | 128 |
| —     | polish: rewrote 87 Potential self lines that only listed the reversed meanings | 87 |
| —     | polish: rewrote 85 Past self lines that only listed the reversed meanings | 85 |
| 12     | self tier, Near Future: People through Astrology (0x00–0x7F) | 128 |
| 13     | self tier, Near Future: Alchemy through Signs (0x80–0xFF) | 128 |
| 14     | self tier, Self: People through Astrology (0x00–0x7F) | 128 |
| 15     | self tier, Self: Alchemy through Signs (0x80–0xFF) | 128 |
| 16     | self tier, Environment: People through Astrology (0x00–0x7F) | 128 |
| 17     | self tier, Environment: Alchemy through Signs (0x80–0xFF) | 128 |
| 18     | self tier, Hopes & Fears: People through Astrology (0x00–0x7F) | 128 |
| 19     | self tier, Hopes & Fears: Alchemy through Signs (0x80–0xFF) | 128 |
| 20     | self tier, Outcome: People through Astrology (0x00–0x7F) | 128 |
| 21     | self tier, Outcome: Alchemy through Signs (0x80–0xFF) | 128 |
| —     | polish: rewrote 118 self lines (Challenge 52, Present 25, Near Future 20, Foundation 11, others 10) that were too thin | 118 |
| 22     | suit tier, Present: People suit, King through Hermit/Guard | 128 |
| 23     | suit tier, Present: People suit, Hermit/Builder through Villain; Mythical suit, Ghost through Devil/Death | 128 |
| 24     | suit tier, Present: Mythical suit, Devil/Vampire through Elf/Unicorn | 128 |
| 25     | suit tier, Present: Mythical suit, Elf/Angel through Golem; Animals suit, Lion through Fox/Eagle | 128 |
| 26     | suit tier, Present: Animals suit, Fox/Hare through Spider/Stag | 128 |
| 27     | suit tier, Present: Animals suit, Spider/Swan through Cat; Plants suit, Rose through Tulip/Cactus | 128 |
| 28     | suit tier, Present: Plants suit, Tulip/Pine through Clover | 128 |
| 29     | suit tier, Present: Plants suit, Mushroom through Herb; Food suit, Apple through Honey/Chili | 128 |
| 30     | suit tier, Present: Food suit, Honey/Cake through Milk/Apple | 128 |
| 31     | suit tier, Present: Food suit, Milk through Candy; Places suit, Castle through Ruin/Monument | 128 |
| 32     | suit tier, Present: Places suit, Ruin/Wall through Hospital/Tower | 128 |
| 33     | suit tier, Present: Places suit, Hospital/Temple through Chapel; Weather suit, Lightning through Cloud/Spring | 128 |
| 34     | suit tier, Present: Weather suit, Cloud/Summer through Eclipse/Tornado | 128 |
| 35     | suit tier, Present: Weather suit, Eclipse/Fog through Heat; Astrology suit, Aries through Scorpio/Sun | 128 |
| 36     | suit tier, Present: Astrology suit, Scorpio/Moon through World; Alchemy suit, Alembic/Vial through Alembic/Mercury | 128 |
| 37     | suit tier, Present: Alchemy suit, Alembic/Salt through Sulfur | 128 |
| 38     | suit tier, Present: Alchemy suit, Quintessence through Egg; Tools suit, Sword through Wand/Hook | 128 |
| 39     | suit tier, Present: Tools suit, Wand/Magnet through Scales/Sword | 128 |
| 40     | suit tier, Present: Tools suit, Scales/Wand through Pickaxe; Treasures suit, Chalice through Gem/Purse | 128 |
| 41     | suit tier, Present: Treasures: Gem to Bell | 128 |
| 42     | suit tier, Present: Treasures: Bell to Feather; Journeys: Door to Compass | 128 |
| 43     | suit tier, Present: Journeys: Compass to Rocket | 128 |
| 44     | suit tier, Present: Journeys: Rocket to Signpost; Body: Eye to Mind | 128 |
| 45     | suit tier, Present: Body: Mind to Pact | 128 |
| 46     | suit tier, Present: Body: Pact to Kiss; Revelry: Masks to Circus | 128 |
| —     | polish: rewrote 447 same-suit Present lines in batches 41–46 that had fallen into one sentence template | 447 |
| 47     | suit tier, Present: Revelry: Circus to Microphone | 128 |
| 48     | suit tier, Present: Revelry: Microphone to Song; Games: Pawn to Spades | 128 |
| 49     | suit tier, Present: Games: Spades to Teddy Bear | 128 |
| 50     | suit tier, Present: Games: Teddy Bear; Signs: Balance to Hourglass | 128 |
| 51     | suit tier, Present: Signs: Peace to Heartbreak (completes the Present suit tier) | 120 |
| 52     | suit tier, Challenge: People: King through Hermit | 128 |
| 53     | suit tier, Challenge: People: Hermit through Villain; Mythical: Ghost to Devil | 128 |
| 54     | suit tier, Challenge: Mythical: Devil through Elf | 128 |
| —     | polish: rewrote the 384 Challenge lines in batches 52–54, which had fallen into one "the reversed X is how it goes wrong" template | 384 |
| 55     | suit tier, Challenge: Mythical: Elf through Golem; Animals: Lion to Fox | 128 |
| 56     | suit tier, Challenge: Animals: Fox through Spider | 128 |
| 57     | suit tier, Challenge: Animals: Spider through Cat; Nature: Rose to Tulip | 128 |
| 58     | suit tier, Challenge: Nature: Tulip through Clover | 128 |
| 59     | suit tier, Challenge: Nature: Mushroom through Herb; Food: Apple to Honey (plus 9 batch-58 lines reworded to vary their openings) | 128 |
| 60     | suit tier, Challenge: Food: Honey through Cherries; Milk / Apple | 128 |
| 61     | suit tier, Challenge: Food: Milk through Candy; Buildings: Castle to Ruin | 128 |
| 62     | suit tier, Challenge: Buildings: Ruin through Hospital (plus 3 batch-61 lines reworded) | 128 |
| 63     | suit tier, Challenge: Buildings: Hospital, Chapel; Weather: Lightning to Snowflake | 64 |
| 64     | suit tier, Challenge: Weather: Snowflake through Cloud | 64 |
| 65     | suit tier, Challenge: Weather: Cloud through Spring | 64 |
| 66     | suit tier, Challenge: Weather: Summer through Eclipse | 64 |
| 67     | suit tier, Challenge: Weather: Eclipse; Astrology: Aries to Cancer | 64 |
| 68     | suit tier, Challenge: Astrology: Cancer through Scorpio | 64 |
| 69     | suit tier, Challenge: Astrology: Scorpio through Pisces; Sun / Aries (plus 1 batch-68 line reworded) | 64 |
| 70     | suit tier, Challenge: Astrology: Sun through World; Alchemy: Alembic | 64 |
| 71     | suit tier, Challenge: Alchemy: Alembic through Stone | 64 |
| 72     | suit tier, Challenge: Alchemy: Stone through Sulfur | 64 |
| 73     | suit tier, Challenge: Alchemy: Quintessence through Transmutation | 64 |
| 74     | suit tier, Challenge: Alchemy: Transmutation through Egg; Objects: Sword to Wand | 64 |
| 75     | suit tier, Challenge: Objects: Wand through Hammer | 64 |
| 76     | suit tier, Challenge: Objects: Hammer through Magnet; Scales / Sword | 64 |
| 77     | suit tier, Challenge: Objects: Scales through Broom | 64 |
| 78     | suit tier, Challenge: Objects: Broom, Pickaxe; Treasures: Chalice to Gem | 64 |
| 79     | suit tier, Challenge: Treasures: Gem through Candle | 64 |
| 80     | suit tier, Challenge: Treasures: Candle through Bell | 64 |
