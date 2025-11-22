package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
)

//go:embed core.exe
var embeddedExe []byte

func main() {
	h := sha256.Sum256(embeddedExe)
	hexCode := hex.EncodeToString(h[:])
	fmt.Println(hexCode)
}
