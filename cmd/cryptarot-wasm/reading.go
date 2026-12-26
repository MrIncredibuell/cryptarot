// Command cryptarot-wasm exposes cryptarot to JavaScript for the static web
// page in web/. Build it with web/build.sh (GOOS=js GOARCH=wasm).
//
// The page works from a reading's bytes, not its input: read hashes a
// question once, and lay rebuilds the same reading from the hex bytes in a
// share link. Both return the reading as JSON.
package main

import (
	"encoding/hex"
	"fmt"

	"github.com/MrIncredibuell/cryptarot"
	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/interpret"
	"github.com/MrIncredibuell/cryptarot/spread"
)

type cardView struct {
	Symbol   string   `json:"symbol"`
	Name     string   `json:"name"`
	Suit     string   `json:"suit"`
	Role     string   `json:"role"`
	Reversed bool     `json:"reversed"`
	Meanings []string `json:"meanings"`
}

type groupView struct {
	Position       string     `json:"position"`
	Cards          []cardView `json:"cards"`
	Interpretation string     `json:"interpretation,omitempty"`
}

type readingView struct {
	Spread string      `json:"spread"`
	Title  string      `json:"title"`
	Deck   string      `json:"deck"`
	Hex    string      `json:"hex"`
	Short  string      `json:"short"`
	Groups []groupView `json:"groups"`
}

type spreadView struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Default bool   `json:"default"`
}

// read hashes input and deals it onto the named spread, exactly like
// `cryptarot -spread name input`.
func read(input, spreadName string) (readingView, error) {
	s, err := spread.Builtin(spreadName)
	if err != nil {
		return readingView{}, err
	}
	r, err := cryptarot.Read([]byte(input), s, deck.Default())
	if err != nil {
		return readingView{}, err
	}
	return view(r), nil
}

// lay deals hex-encoded bytes (from a share link) onto the named spread.
func lay(hexBytes, spreadName string) (readingView, error) {
	s, err := spread.Builtin(spreadName)
	if err != nil {
		return readingView{}, err
	}
	data, err := hex.DecodeString(hexBytes)
	if err != nil {
		return readingView{}, fmt.Errorf("reading %q is not valid hex", hexBytes)
	}
	r, err := s.Lay(deck.Default(), data)
	if err != nil {
		return readingView{}, err
	}
	return view(r), nil
}

func spreads() []spreadView {
	var out []spreadView
	for _, s := range spread.Builtins() {
		out = append(out, spreadView{Name: s.Name, Title: s.Title, Default: s.Name == spread.DefaultName})
	}
	return out
}

func view(r spread.Reading) readingView {
	v := readingView{
		Spread: r.Spread.Name,
		Title:  r.Spread.Title,
		Deck:   r.Deck,
		Hex:    hex.EncodeToString(r.Bytes()),
		Short:  r.Short(),
		Groups: make([]groupView, len(r.Groups)),
	}
	for i, g := range r.Groups {
		gv := groupView{Position: g.Position, Cards: make([]cardView, len(g.Cards))}
		for j, c := range g.Cards {
			gv.Cards[j] = cardView{
				Symbol:   c.Symbol,
				Name:     c.Name,
				Suit:     c.Suit,
				Role:     c.Role,
				Reversed: c.Reversed,
				Meanings: c.Meanings(),
			}
		}
		if text, ok := interpret.Group(deck.Default(), g); ok {
			gv.Interpretation = text
		}
		v.Groups[i] = gv
	}
	return v
}
