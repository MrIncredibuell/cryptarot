//go:build !nopairs

package deck

import "embed"

// builtinFS holds the built-in decks and their bespoke pair interpretations.
// Build with -tags nopairs to leave the .pairs files out (the web page does
// this and loads them separately; see Deck.WithPairs).
//
//go:embed decks/*.deck decks/*.pairs
var builtinFS embed.FS
