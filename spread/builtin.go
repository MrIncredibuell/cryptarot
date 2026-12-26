package spread

import (
	"fmt"
	"strings"
)

// DefaultName is the spread used when none is specified.
const DefaultName = "three"

var builtins = []Spread{
	{
		Name:      "single",
		Title:     "Single Draw",
		GroupSize: 4,
		Positions: []string{"Reading"},
	},
	{
		Name:      "three",
		Title:     "Past, Present, Future",
		GroupSize: 4,
		Positions: []string{"Past", "Present", "Future"},
	},
	{
		Name:      "cross",
		Title:     "Celtic Cross",
		GroupSize: 2,
		Positions: []string{
			"Present", "Challenge", "Foundation", "Past", "Potential",
			"Near Future", "Self", "Environment", "Hopes & Fears", "Outcome",
		},
	},
}

// Builtins returns the built-in spreads in display order.
func Builtins() []Spread {
	out := make([]Spread, len(builtins))
	for i, s := range builtins {
		s.Positions = append([]string(nil), s.Positions...)
		out[i] = s
	}
	return out
}

// HasPosition reports whether any built-in spread has the named position,
// ignoring case.
func HasPosition(name string) bool {
	for _, s := range builtins {
		for _, p := range s.Positions {
			if strings.EqualFold(p, strings.TrimSpace(name)) {
				return true
			}
		}
	}
	return false
}

// Builtin returns the built-in spread with the given name.
func Builtin(name string) (Spread, error) {
	for _, s := range Builtins() {
		if s.Name == name {
			return s, nil
		}
	}
	names := make([]string, len(builtins))
	for i, s := range builtins {
		names[i] = s.Name
	}
	return Spread{}, fmt.Errorf("unknown spread %q (have %s)", name, strings.Join(names, ", "))
}
