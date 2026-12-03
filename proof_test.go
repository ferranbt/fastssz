package ssz

import (
	"crypto/sha256"
	"testing"
)

func TestGetPathLength(t *testing.T) {
	cases := []struct {
		index, length int
	}{
		{1, 0},
		{2, 1},
		{3, 1},
		{1<<49 - 1, 48},
		{1 << 49, 49},
		{1<<50 - 2, 49},
		{1<<53 + 1, 53},
		{1<<62 - 1, 61},
	}
	for _, c := range cases {
		if got := getPathLength(c.index); got != c.length {
			t.Errorf("getPathLength(%d) = %d, want %d", c.index, got, c.length)
		}
	}
}

func TestVerifyProofIndexBelowPowerOfTwo(t *testing.T) {
	// The rightmost leaf of a tree of depth 48 has the index 2^49 - 1.
	index := 1<<49 - 1
	depth := 48

	leaf := make([]byte, 32)
	leaf[0] = 0x01
	node := leaf
	hashes := make([][]byte, depth)
	for i := range hashes {
		hashes[i] = make([]byte, 32)
		hashes[i][0] = byte(i + 2)
		// every bit of the index is set, so each sibling is on the left
		sum := sha256.Sum256(append(append([]byte{}, hashes[i]...), node...))
		node = sum[:]
	}

	ok, err := VerifyProof(node, &Proof{Index: index, Leaf: leaf, Hashes: hashes})
	if err != nil {
		t.Fatalf("VerifyProof returned an error: %v", err)
	}
	if !ok {
		t.Fatal("VerifyProof rejected a valid proof")
	}
}
