package deck

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ParseError describes a problem at a specific line of a deck file.
type ParseError struct {
	File string // set for files other than the deck itself, e.g. "classic.pairs"
	Line int    // 1-based; 0 if the problem is not tied to a line
	Msg  string
}

func (e *ParseError) Error() string {
	prefix := "deck: "
	if e.File != "" {
		prefix += e.File + ": "
	}
	if e.Line == 0 {
		return prefix + e.Msg
	}
	return fmt.Sprintf("%sline %d: %s", prefix, e.Line, e.Msg)
}

// Load reads and validates a deck file. The deck is named after the file,
// without its extension. If a bespoke pairs file with the same name sits
// alongside it (e.g. my.pairs next to my.deck), it is loaded too; see
// Deck.WithPairs.
func Load(path string) (*Deck, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	d, err := Parse(name, f)
	if err != nil {
		return nil, err
	}

	pf, err := os.Open(strings.TrimSuffix(path, filepath.Ext(path)) + PairsExt)
	if errors.Is(err, fs.ErrNotExist) {
		return d, nil
	} else if err != nil {
		return nil, err
	}
	defer pf.Close()
	return d.WithPairs(pf)
}

// Parse reads and validates a deck in the text format:
//
//	# comment
//	[Suit Name]                          # trailing comments allowed
//	symbol | name | upright, ... | reversed, ...
//
// All problems found are reported together (joined with errors.Join), each as
// a *ParseError carrying its line number, to make hand-editing easier.
func Parse(name string, r io.Reader) (*Deck, error) {
	p := parser{
		deck: &Deck{
			name:     name,
			bySymbol: make(map[string]byte, NumCards),
			byName:   make(map[string]byte, NumCards),
		},
		suitNames: make(map[string]int),
	}

	sc := bufio.NewScanner(r)
	line := 0
	for sc.Scan() {
		line++
		p.parseLine(line, trimByteOrderMark(line, sc.Text()))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	p.finish()

	if len(p.errs) > 0 {
		return nil, errors.Join(p.errs...)
	}
	return p.deck, nil
}

type parser struct {
	deck      *Deck
	suit      int    // index of current suit (valid once nSuits > 0)
	suitName  string // name of current suit
	suitLine  int    // line of current suit header
	nSuits    int
	nCards    int // cards in current suit
	suitNames map[string]int
	errs      []error
}

func (p *parser) errorf(line int, format string, args ...any) {
	p.errs = append(p.errs, &ParseError{Line: line, Msg: fmt.Sprintf(format, args...)})
}

func (p *parser) parseLine(line int, text string) {
	text = stripComment(text)
	if text == "" {
		return
	}
	if strings.HasPrefix(text, "[") {
		p.parseSuit(line, text)
		return
	}
	p.parseCard(line, text)
}

// trimByteOrderMark removes the U+FEFF that some Windows editors put at the
// start of UTF-8 files. It's invisible, so an error about it would be baffling.
func trimByteOrderMark(line int, text string) string {
	if line == 1 {
		return strings.TrimPrefix(text, "\ufeff")
	}
	return text
}

// stripComment removes full-line comments and trailing comments that start
// with whitespace followed by '#'.
func stripComment(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		return ""
	}
	for i := 1; i < len(s); i++ {
		if s[i] == '#' && (s[i-1] == ' ' || s[i-1] == '\t') {
			return strings.TrimSpace(s[:i])
		}
	}
	return s
}

func (p *parser) parseSuit(line int, text string) {
	if p.nSuits > 0 {
		p.checkSuitSize()
	}
	if !strings.HasSuffix(text, "]") {
		p.errorf(line, "malformed suit header %q", text)
	}
	name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(text, "["), "]"))
	if name == "" {
		p.errorf(line, "empty suit name")
	}
	if prev, ok := p.suitNames[normalizeName(name)]; ok && name != "" {
		p.errorf(line, "duplicate suit %q (first defined on line %d)", name, prev)
	}
	p.suitNames[normalizeName(name)] = line

	p.suit = p.nSuits
	p.suitName = name
	p.suitLine = line
	p.nSuits++
	p.nCards = 0
	if p.suit < NumSuits {
		p.deck.suits[p.suit] = name
	} else if p.suit == NumSuits {
		p.errorf(line, "too many suits: a deck has exactly %d", NumSuits)
	}
}

func (p *parser) parseCard(line int, text string) {
	if p.nSuits == 0 {
		p.errorf(line, "card before any [Suit] header")
		return
	}
	defer func() { p.nCards++ }()

	fields := strings.Split(text, "|")
	if len(fields) != 4 {
		p.errorf(line, "expected 4 '|'-separated fields (symbol | name | upright | reversed), got %d", len(fields))
		return
	}
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	symbol, name := fields[0], fields[1]

	ok := true
	if err := validateSymbol(symbol); err != nil {
		p.errorf(line, "symbol %q: %v", symbol, err)
		ok = false
	}
	if name == "" {
		p.errorf(line, "card name is empty")
		ok = false
	}
	upright, err := parseMeanings(fields[2])
	if err != nil {
		p.errorf(line, "upright meanings: %v", err)
		ok = false
	}
	reversed, err := parseMeanings(fields[3])
	if err != nil {
		p.errorf(line, "reversed meanings: %v", err)
		ok = false
	}

	// Cards past the 16th (or in a 17th+ suit) are reported by the count
	// checks; don't store them.
	if p.suit >= NumSuits || p.nCards >= CardsPerSuit {
		return
	}
	value := byte(p.suit<<4 | p.nCards)

	if ok {
		if prev, dup := p.deck.bySymbol[normalizeSymbol(symbol)]; dup {
			p.errorf(line, "duplicate symbol %s (already used by %s)", symbol, p.deck.cards[prev].Name)
			ok = false
		}
		if prev, dup := p.deck.byName[normalizeName(name)]; dup {
			p.errorf(line, "duplicate card name %q (already used by %s)", name, p.deck.cards[prev].Symbol)
			ok = false
		}
	}
	if !ok {
		return
	}

	p.deck.cards[value] = Card{
		Value:    value,
		Symbol:   symbol,
		Name:     name,
		Suit:     p.deck.suits[p.suit],
		Upright:  upright,
		Reversed: reversed,
	}
	p.deck.bySymbol[normalizeSymbol(symbol)] = value
	p.deck.byName[normalizeName(name)] = value
}

func (p *parser) checkSuitSize() {
	if p.nCards != CardsPerSuit {
		p.errorf(p.suitLine, "suit %q has %d cards; want %d", p.suitName, p.nCards, CardsPerSuit)
	}
}

func (p *parser) finish() {
	if p.nSuits > 0 {
		p.checkSuitSize()
	}
	if p.nSuits < NumSuits {
		p.errorf(0, "deck has %d suits; want %d", p.nSuits, NumSuits)
	}
}

// validateSymbol requires a single code point (optionally followed by
// U+FE0F). This rules out ZWJ sequences, skin-tone modifiers, flags and
// keycaps, which render inconsistently across platforms.
func validateSymbol(s string) error {
	if s == "" {
		return errors.New("empty symbol")
	}
	core := strings.TrimSuffix(s, string(variationSelector16))
	if utf8.RuneCountInString(core) != 1 {
		return fmt.Errorf("must be a single emoji code point (got %d code points)", utf8.RuneCountInString(core))
	}
	r, _ := utf8.DecodeRuneInString(core)
	if r < 0x80 || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
		return errors.New("must be an emoji, not a letter, digit or ASCII character")
	}
	return nil
}

func parseMeanings(s string) ([]string, error) {
	if strings.TrimSpace(s) == "" {
		return nil, errors.New("at least one meaning is required")
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, m := range parts {
		m = strings.TrimSpace(m)
		if m == "" {
			return nil, errors.New("empty meaning (stray comma?)")
		}
		out = append(out, m)
	}
	return out, nil
}
