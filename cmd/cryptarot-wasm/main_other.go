//go:build !(js && wasm)

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "cryptarot-wasm only runs in a browser; build it with web/build.sh")
	os.Exit(1)
}
