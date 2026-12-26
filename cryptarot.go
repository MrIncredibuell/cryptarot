// Package cryptarot turns arbitrary input into a tarot-style reading. The
// input is hashed with SHAKE256 to exactly as many bytes as the spread needs,
// and those bytes are dealt onto the spread as cards.
package cryptarot

import (
	"crypto/sha3"

	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/spread"
)

// hashDomain prefixes every hash so readings stay stable if the hashing
// scheme ever changes (bump the version) and never collide with other
// SHAKE256 uses of the same input.
const hashDomain = "cryptarot/v1"

// Hash derives n bytes from input for the named spread. The spread name is
// mixed in, so the same input gives independent readings in different
// spreads instead of one being a prefix of another.
func Hash(input []byte, spreadName string, n int) []byte {
	h := sha3.NewSHAKE256()
	h.Write([]byte(hashDomain))
	h.Write([]byte{0})
	h.Write([]byte(spreadName))
	h.Write([]byte{0})
	h.Write(input)
	out := make([]byte, n)
	h.Read(out)
	return out
}

// Read hashes input and lays it out on spread s using deck d.
func Read(input []byte, s spread.Spread, d *deck.Deck) (spread.Reading, error) {
	if err := s.Validate(); err != nil {
		return spread.Reading{}, err
	}
	return s.Lay(d, Hash(input, s.Name, s.Size()))
}
