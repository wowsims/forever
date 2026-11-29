package rounds

import (
	"math/rand/v2"
	"testing"
)

func TestSumsAddIsBlocksOfOne(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	var byValue, byBlock Sums
	for range 1000 {
		v := rng.NormFloat64() * 1e3
		byValue.Add(v)
		byBlock.AddBlock(v, 1, v*v)
	}
	if byValue != byBlock {
		t.Fatalf("Add gives %+v, AddBlock of one-value blocks %+v", byValue, byBlock)
	}
}
