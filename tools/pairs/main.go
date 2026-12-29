// Command pairs tracks progress on a deck's bespoke pair interpretations
// (see docs/bespoke-pairs.md) and prints the next batch to write.
//
//	go run ./tools/pairs                               # coverage report
//	go run ./tools/pairs -next 50 -position Outcome    # next 50 missing pairs
//	go run ./tools/pairs -next 50 -position Outcome -tier suit
//
// -next prints a ready-to-fill section: each missing pair as a comment with
// both cards' meanings, followed by "aspect | shadow |" with the
// interpretation left blank. Unfilled lines fail to parse, so a batch can't
// be committed half-written by accident.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/spread"
)

// tiers are worked through in order; each includes the ones before it.
var tiers = []struct {
	name, desc string
	in         func(a, s deck.Card) bool
}{
	{"self", "a card paired with itself", func(a, s deck.Card) bool { return a.Value == s.Value }},
	{"suit", "both cards from the same suit", func(a, s deck.Card) bool { return a.SuitIndex() == s.SuitIndex() }},
	{"all", "every pair", func(a, s deck.Card) bool { return true }},
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command with the given arguments (excluding the program
// name) and returns its exit code: 0 on success or when help is requested,
// 1 if the deck can't be loaded, and 2 for invalid flags.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pairs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	deckName := fs.String("deck", deck.DefaultName, "built-in deck name, or path to a .deck file")
	next := fs.Int("next", 0, "print the next `n` missing pairs for -position, ready to fill in")
	position := fs.String("position", "", "position for -next, e.g. Outcome")
	tierName := fs.String("tier", "self", "tier for -next: self, suit or all")
	if err := fs.Parse(args); err != nil {
		// Parse has already printed the usage; asking for help isn't a failure.
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	// The loop below stops when its count equals *next, which a negative
	// value would never reach.
	if *next < 0 {
		fmt.Fprintln(stderr, "pairs: -next must not be negative")
		return 2
	}

	var d *deck.Deck
	var err error
	if strings.ContainsAny(*deckName, `/\`) || strings.HasSuffix(*deckName, ".deck") {
		d, err = deck.Load(*deckName)
	} else {
		d, err = deck.Builtin(*deckName)
	}
	if err != nil {
		fmt.Fprintln(stderr, "pairs:", err)
		return 1
	}

	positions := pairPositions()
	if *next == 0 {
		report(stdout, d, positions)
		return 0
	}

	pos, ok := find(positions, *position)
	if !ok {
		fmt.Fprintf(stderr, "pairs: -position must be one of: %s\n", strings.Join(positions, ", "))
		return 2
	}
	tier := -1
	for i, t := range tiers {
		if t.name == *tierName {
			tier = i
		}
	}
	if tier < 0 {
		fmt.Fprintln(stderr, "pairs: -tier must be self, suit or all")
		return 2
	}

	fmt.Fprintf(stdout, "[%s]\n", pos)
	n := 0
	lastAspect := -1
	for a := range deck.NumCards {
		for s := range deck.NumCards {
			ac, sc := d.Card(byte(a)), d.Card(byte(s))
			if !tiers[tier].in(ac, sc) {
				continue
			}
			if _, done := d.PairText(pos, ac.Value, sc.Value); done {
				continue
			}
			if n == *next {
				return 0
			}
			if a != lastAspect {
				fmt.Fprintf(stdout, "\n# %s %s (%s)\n", ac.Symbol, ac.Name, strings.Join(ac.Upright, ", "))
				lastAspect = a
			}
			fmt.Fprintf(stdout, "#   / %s %s reversed (%s)\n", sc.Symbol, sc.Name, strings.Join(sc.Reversed, ", "))
			fmt.Fprintf(stdout, "%s | %s |\n", ac.Name, sc.Name)
			n++
		}
	}
	if n == 0 {
		fmt.Fprintf(stdout, "# nothing left in tier %q for %s\n", tiers[tier].name, pos)
	}
	return 0
}

// report prints how many pairs each position has, per tier.
func report(w io.Writer, d *deck.Deck, positions []string) {
	fmt.Fprintf(w, "Bespoke pair interpretations in %s%s (any-position text counts for every position)\n\n", d.Name(), deck.PairsExt)
	fmt.Fprintf(w, "%-14s", "position")
	for _, t := range tiers {
		fmt.Fprintf(w, " %15s", t.name)
	}
	fmt.Fprintln(w)
	totals := make([][2]int, len(tiers))
	for _, p := range positions {
		fmt.Fprintf(w, "%-14s", p)
		for i, t := range tiers {
			done, want := coverage(d, p, t.in)
			totals[i][0] += done
			totals[i][1] += want
			fmt.Fprintf(w, " %15s", fmt.Sprintf("%d/%d", done, want))
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "%-14s", "total")
	for _, t := range totals {
		fmt.Fprintf(w, " %15s", fmt.Sprintf("%d/%d", t[0], t[1]))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "\nTiers:")
	for _, t := range tiers {
		fmt.Fprintf(w, "  %-5s %s\n", t.name, t.desc)
	}
}

func coverage(d *deck.Deck, position string, in func(a, s deck.Card) bool) (done, want int) {
	for a := range deck.NumCards {
		for s := range deck.NumCards {
			ac, sc := d.Card(byte(a)), d.Card(byte(s))
			if !in(ac, sc) {
				continue
			}
			want++
			if _, ok := d.PairText(position, ac.Value, sc.Value); ok {
				done++
			}
		}
	}
	return done, want
}

// pairPositions lists the positions of the built-in pair spreads, the only
// ones that get pair interpretations.
func pairPositions() []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range spread.Builtins() {
		if s.GroupSize != 2 {
			continue
		}
		for _, p := range s.Positions {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

func find(positions []string, name string) (string, bool) {
	for _, p := range positions {
		if strings.EqualFold(p, strings.TrimSpace(name)) {
			return p, true
		}
	}
	return "", false
}
