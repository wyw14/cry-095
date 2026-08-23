package ids

import (
	"crypto/rand"
	"encoding/hex"
	"sync/atomic"
)

type Generator struct {
	prefix  string
	counter atomic.Uint64
}

func New(prefix string) *Generator { return &Generator{prefix: prefix} }
func (g *Generator) NewID() string {
	var random [6]byte
	_, _ = rand.Read(random[:])
	return g.prefix + "_" + hex.EncodeToString(random[:]) + "_" + format(g.counter.Add(1))
}
func format(value uint64) string {
	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
	if value == 0 {
		return "0"
	}
	var out [13]byte
	i := len(out)
	for value > 0 {
		i--
		out[i] = alphabet[value%36]
		value /= 36
	}
	return string(out[i:])
}
