package interpret

import (
	"fmt"
	"os"
	"testing"

	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/spread"
)

// TestSamples prints example interpretations for every cross position, for
// reviewing template changes by eye:
//
//	SAMPLES=1 go test -run TestSamples -v ./interpret
func TestSamples(t *testing.T) {
	if os.Getenv("SAMPLES") == "" {
		t.Skip()
	}
	d := deck.Default()
	s, _ := spread.Builtin("cross")
	for i, p := range s.Positions {
		fmt.Println("==", p)
		for j := range 8 {
			x := mix(uint64(i*1000 + j + 7))
			a, b := byte(x), byte(x>>8)
			fmt.Println(" -", Pair(d, p, draw(d, a, false), draw(d, b, true)))
		}
	}
}
