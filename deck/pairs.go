package deck

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// PairsExt is the extension of a deck's bespoke pair interpretations file.
// Load and Builtin read "name.pairs" alongside "name.deck" if it exists.
const PairsExt = ".pairs"

// pairKey identifies a bespoke interpretation: an upright aspect card
// followed by a reversed shadow card, in one position or ("") any position.
type pairKey struct {
	position string // normalized
	aspect   byte
	shadow   byte
}

// PairText returns the deck's bespoke interpretation of aspect (upright)
// followed by shadow (reversed) in position, if it has one. Text written for
// that position wins over text written for any position. It is safe to call
// on a nil Deck.
func (d *Deck) PairText(position string, aspect, shadow byte) (string, bool) {
	if d == nil || len(d.pairs) == 0 {
		return "", false
	}
	if t, ok := d.pairs[pairKey{normalizeName(position), aspect, shadow}]; ok {
		return t, true
	}
	t, ok := d.pairs[pairKey{"", aspect, shadow}]
	return t, ok
}

// NumPairs returns how many bespoke pair interpretations the deck has.
func (d *Deck) NumPairs() int { return len(d.pairs) }

// PairPositions returns the positions named by the deck's bespoke pair
// interpretations, as written and sorted. Interpretations for any position
// are not included.
func (d *Deck) PairPositions() []string {
	out := make([]string, 0, len(d.pairPositions))
	for _, p := range d.pairPositions {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// WithPairs returns a copy of d with the bespoke pair interpretations read
// from r, replacing any d already had. The format is:
//
//	# comment
//	[Outcome]                        following lines apply to Outcome only
//	aspect | shadow | interpretation
//	[*]                              following lines apply to any position
//
// Lines before the first [section] also apply to any position. Cards are
// given by name or symbol. The aspect is read upright and the shadow
// reversed, so "King | Storm" and "Storm | King" are different pairs.
// Interpretations may use the placeholders {A}, {S} (card names) and {a},
// {s}, {a^}, {s^} (meanings), like the generated ones. Problems are reported
// together, as *ParseError values naming the file.
func (d *Deck) WithPairs(r io.Reader) (*Deck, error) {
	cp := *d
	cp.pairs = make(map[pairKey]string)
	cp.pairPositions = make(map[string]string)
	file := d.name + PairsExt

	var errs []error
	errorf := func(line int, format string, args ...any) {
		errs = append(errs, &ParseError{File: file, Line: line, Msg: fmt.Sprintf(format, args...)})
	}
	firstLine := make(map[pairKey]int)
	position := "" // current section; "" for any position

	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	line := 0
	for sc.Scan() {
		line++
		text := stripComment(trimByteOrderMark(line, sc.Text()))
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, "[") {
			name, ok := strings.CutSuffix(text[1:], "]")
			name = strings.TrimSpace(name)
			switch {
			case !ok:
				errorf(line, "malformed section header %q", text)
			case name == "":
				errorf(line, "empty section name (use [*] for any position)")
			case name == "*":
				position = ""
			default:
				position = name
			}
			continue
		}
		fields := strings.Split(text, "|")
		if len(fields) != 3 {
			errorf(line, "expected 3 '|'-separated fields (aspect | shadow | interpretation), got %d", len(fields))
			continue
		}
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		interp := fields[2]

		ok := true
		aspect, found := cp.lookup(fields[0])
		if !found {
			errorf(line, "unknown aspect card %q", fields[0])
			ok = false
		}
		shadow, found := cp.lookup(fields[1])
		if !found {
			errorf(line, "unknown shadow card %q", fields[1])
			ok = false
		}
		if interp == "" {
			errorf(line, "empty interpretation")
			ok = false
		}
		if !ok {
			continue
		}

		k := pairKey{normalizeName(position), aspect.Value, shadow.Value}
		if prev, dup := firstLine[k]; dup {
			errorf(line, "duplicate interpretation for %s / %s%s (first on line %d)",
				aspect.Name, shadow.Name, inPosition(position), prev)
			continue
		}
		firstLine[k] = line
		cp.pairs[k] = interp
		if position != "" {
			cp.pairPositions[k.position] = position
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("deck: %s: %w", file, err)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return &cp, nil
}

// lookup finds a card by name or symbol.
func (d *Deck) lookup(s string) (Card, bool) {
	if c, ok := d.ByName(s); ok {
		return c, true
	}
	return d.BySymbol(s)
}

func inPosition(position string) string {
	if position == "" {
		return ""
	}
	return " in " + position
}
