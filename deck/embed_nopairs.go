//go:build nopairs

package deck

import "embed"

// builtinFS holds only the built-in decks. With the nopairs tag, Builtin
// returns decks without bespoke pairs, so readings use the templates unless
// the caller adds pairs with Deck.WithPairs.
//
//go:embed decks/*.deck
var builtinFS embed.FS
