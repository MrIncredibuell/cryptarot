package deck

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"
)

// DefaultName is the name of the deck returned by Default.
const DefaultName = "classic"

//go:embed decks/*.deck decks/*.pairs
var builtinFS embed.FS

var (
	builtinMu    sync.Mutex
	builtinCache = map[string]*Deck{}
)

// Builtin returns the embedded deck with the given name (e.g. "classic"),
// along with its bespoke pair interpretations, if it has any.
func Builtin(name string) (*Deck, error) {
	builtinMu.Lock()
	defer builtinMu.Unlock()
	if d, ok := builtinCache[name]; ok {
		return d, nil
	}
	f, err := builtinFS.Open(path.Join("decks", name+".deck"))
	if err != nil {
		return nil, fmt.Errorf("deck: no built-in deck %q (have %s)", name, strings.Join(BuiltinNames(), ", "))
	}
	defer f.Close()
	d, err := Parse(name, f)
	if err != nil {
		return nil, err
	}
	if pf, err := builtinFS.Open(path.Join("decks", name+PairsExt)); err == nil {
		defer pf.Close()
		if d, err = d.WithPairs(pf); err != nil {
			return nil, err
		}
	}
	builtinCache[name] = d
	return d, nil
}

// BuiltinNames lists the embedded decks, sorted.
func BuiltinNames() []string {
	entries, _ := fs.ReadDir(builtinFS, "decks")
	var names []string
	for _, e := range entries {
		if n, ok := strings.CutSuffix(e.Name(), ".deck"); ok {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// Default returns the classic deck. It panics if the embedded deck is
// invalid, which the package tests guard against.
func Default() *Deck {
	d, err := Builtin(DefaultName)
	if err != nil {
		panic(err)
	}
	return d
}
