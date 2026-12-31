// Command cryptarot hashes its input and deals the result as a tarot-style
// reading.
//
//	cryptarot "will it rain tomorrow?"
//	echo "hello world" | cryptarot -spread cross
package main

import (
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/MrIncredibuell/cryptarot"
	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/interpret"
	"github.com/MrIncredibuell/cryptarot/spread"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cryptarot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: cryptarot [flags] [text...]\n\n")
		fmt.Fprintf(stderr, "Hashes text (or stdin, if no text is given) and deals a reading.\n\n")
		fs.PrintDefaults()
	}
	spreadName := fs.String("spread", spread.DefaultName, "spread to deal (see -list)")
	deckName := fs.String("deck", deck.DefaultName, "built-in deck name, or path to a .deck file")
	format := fs.String("format", "text", "output format: text, short (symbols only) or markdown")
	short := fs.Bool("short", false, "shorthand for -format short")
	showHex := fs.Bool("hex", false, "also print the hashed bytes in hex")
	raw := fs.Bool("raw", false, "hash stdin exactly, without trimming a trailing newline")
	list := fs.Bool("list", false, "list built-in spreads and decks, then exit")
	interpretOn := fs.Bool("interpret", true, "add a written interpretation for each pair (e.g. in the cross spread)")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if *list {
		printList(stdout)
		return 0
	}
	if *short {
		*format = "short"
	}
	switch *format {
	case "text", "short", "markdown":
	default:
		fmt.Fprintf(stderr, "cryptarot: unknown format %q (want text, short or markdown)\n", *format)
		return 2
	}

	s, err := spread.Builtin(*spreadName)
	if err != nil {
		fmt.Fprintln(stderr, "cryptarot:", err)
		return 2
	}
	d, err := loadDeck(*deckName)
	if err != nil {
		fmt.Fprintln(stderr, "cryptarot:", err)
		return 1
	}

	var input []byte
	if fs.NArg() > 0 {
		input = []byte(strings.Join(fs.Args(), " "))
	} else {
		input, err = io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "cryptarot: reading stdin:", err)
			return 1
		}
		if !*raw {
			input = bytes.TrimSuffix(input, []byte("\n"))
			input = bytes.TrimSuffix(input, []byte("\r"))
		}
	}

	r, err := cryptarot.Read(input, s, d)
	if err != nil {
		fmt.Fprintln(stderr, "cryptarot:", err)
		return 1
	}

	switch *format {
	case "short":
		fmt.Fprintln(stdout, r.Short())
	case "markdown":
		printMarkdown(stdout, r, d, *interpretOn)
	default:
		printReading(stdout, r, d, *interpretOn)
	}
	if *showHex {
		fmt.Fprintln(stdout, hex.EncodeToString(r.Bytes()))
	}
	return 0
}

// loadDeck treats name as a file path if it looks like one, otherwise as a
// built-in deck name. It also checks that the deck's bespoke pair
// interpretations only name positions that some pair spread has, since text
// for any other position would be silently ignored.
func loadDeck(name string) (*deck.Deck, error) {
	var d *deck.Deck
	var err error
	if strings.ContainsAny(name, `/\`) || strings.HasSuffix(name, ".deck") {
		d, err = deck.Load(name)
	} else {
		d, err = deck.Builtin(name)
	}
	if err != nil {
		return nil, err
	}
	for _, p := range d.PairPositions() {
		if !spread.HasPairPosition(p) {
			return nil, fmt.Errorf("%s%s: no pair spread has the position %q", d.Name(), deck.PairsExt, p)
		}
	}
	return d, nil
}

func printReading(w io.Writer, r spread.Reading, d *deck.Deck, withInterpretation bool) {
	nameWidth := 0
	for _, g := range r.Groups {
		for _, c := range g.Cards {
			nameWidth = max(nameWidth, utf8.RuneCountInString(cardLabel(c)))
		}
	}
	fmt.Fprintf(w, "%s  (deck: %s)\n", r.Spread.Title, r.Deck)
	for _, g := range r.Groups {
		fmt.Fprintf(w, "\n%s\n", strings.ToUpper(g.Position))
		for _, c := range g.Cards {
			label := cardLabel(c)
			pad := strings.Repeat(" ", nameWidth-utf8.RuneCountInString(label))
			fmt.Fprintf(w, "  %-8s %s  %s%s  %s\n",
				c.Role, c.Symbol, label, pad, strings.Join(c.Meanings(), " · "))
		}
		if !withInterpretation {
			continue
		}
		if text, ok := interpret.Group(d, g); ok {
			fmt.Fprintln(w)
			for _, line := range wrap(text, 72) {
				fmt.Fprintf(w, "  %s\n", line)
			}
		}
	}
}

// wrap breaks text into lines of at most width runes, splitting on spaces.
func wrap(text string, width int) []string {
	var lines []string
	var cur strings.Builder
	for _, word := range strings.Fields(text) {
		if cur.Len() > 0 && utf8.RuneCountInString(cur.String())+1+utf8.RuneCountInString(word) > width {
			lines = append(lines, cur.String())
			cur.Reset()
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
		}
		cur.WriteString(word)
	}
	if cur.Len() > 0 {
		lines = append(lines, cur.String())
	}
	return lines
}

func cardLabel(c spread.Draw) string {
	if c.Reversed {
		return c.Name + " " + spread.ReversedMark
	}
	return c.Name
}

func printList(w io.Writer) {
	fmt.Fprintln(w, "Spreads:")
	for _, s := range spread.Builtins() {
		def := ""
		if s.Name == spread.DefaultName {
			def = " (default)"
		}
		positions := "positions"
		if len(s.Positions) == 1 {
			positions = "position"
		}
		fmt.Fprintf(w, "  %-8s %s: %d %s × %d cards%s\n",
			s.Name, s.Title, len(s.Positions), positions, s.GroupSize, def)
	}
	fmt.Fprintln(w, "\nDecks:")
	for _, n := range deck.BuiltinNames() {
		def := ""
		if n == deck.DefaultName {
			def = " (default)"
		}
		if d, err := deck.Builtin(n); err == nil && d.NumPairs() > 0 {
			def += fmt.Sprintf(" (%d bespoke pair interpretations)", d.NumPairs())
		}
		fmt.Fprintf(w, "  %s%s\n", n, def)
	}
}
