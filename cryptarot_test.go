package cryptarot

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/MrIncredibuell/cryptarot/deck"
	"github.com/MrIncredibuell/cryptarot/spread"
)

func TestHashDeterministic(t *testing.T) {
	a := Hash([]byte("hello"), "three", 12)
	b := Hash([]byte("hello"), "three", 12)
	if !bytes.Equal(a, b) || len(a) != 12 {
		t.Fatalf("not deterministic: %x %x", a, b)
	}
	if bytes.Equal(a, Hash([]byte("hello!"), "three", 12)) {
		t.Error("different inputs gave the same hash")
	}
}

func TestHashSeparatesSpreads(t *testing.T) {
	single := Hash([]byte("hello"), "single", 4)
	three := Hash([]byte("hello"), "three", 12)
	if bytes.Equal(single, three[:4]) {
		t.Error("single reading is a prefix of three reading")
	}
}

// TestHashStable pins the hash output so accidental changes to the scheme
// (which would change everyone's readings) are caught.
func TestHashStable(t *testing.T) {
	// Cross-checked with Python:
	//   hashlib.shake_256(b"cryptarot/v1\x00three\x00hello world").hexdigest(12)
	got := Hash([]byte("hello world"), "three", 12)
	const want = "7e1a7d6e650b7fbeef983f15"
	if hex.EncodeToString(got) != want {
		t.Errorf("Hash = %x, want %s", got, want)
	}
}

func TestRead(t *testing.T) {
	s, _ := spread.Builtin("cross")
	r, err := Read([]byte("question"), s, deck.Default())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Groups) != 10 || len(r.Bytes()) != 20 {
		t.Errorf("reading shape: %d groups, %d bytes", len(r.Groups), len(r.Bytes()))
	}
}
