package codec

import (
	"bytes"
	"strings"
	"testing"

	"github.com/MrIncredibuell/cryptarot/deck"
)

func TestRoundTripAllBytes(t *testing.T) {
	d := deck.Default()
	data := make([]byte, deck.NumCards)
	for i := range data {
		data[i] = byte(i)
	}
	got, err := Decode(d, Symbols(Encode(d, data)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("round trip mismatch:\n got %x\nwant %x", got, data)
	}
}

func TestDecodeIgnoresWhitespaceAndVS16(t *testing.T) {
	d := deck.Default()
	got, err := Decode(d, " 🤴\t👸\n🗡  🗡️ ")
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0x00, 0x01, 0x90, 0x90}; !bytes.Equal(got, want) {
		t.Errorf("got %x, want %x", got, want)
	}
}

func TestDecodeUnknownSymbol(t *testing.T) {
	_, err := Decode(deck.Default(), "🤴x")
	if err == nil || !strings.Contains(err.Error(), "not a card") {
		t.Errorf("err = %v", err)
	}
}

func TestDecodeEmpty(t *testing.T) {
	got, err := Decode(deck.Default(), "")
	if err != nil || len(got) != 0 {
		t.Errorf("got %x, %v", got, err)
	}
}
