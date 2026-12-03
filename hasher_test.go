package ssz

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/prysmaticlabs/gohashtree"
)

func TestDepth(t *testing.T) {
	cases := []struct {
		Num uint64
		Res uint8
	}{
		{0, 0},
		{1, 0},
		{2, 1},
		{3, 2},
		{4, 2},
		{5, 3},
		{6, 3},
		{7, 3},
		{8, 3},
		{9, 4},
		{16, 4},
		{1024, 10},
		{1<<32 + 1, 33},
		{1<<40 + 1, 41},
	}
	for _, c := range cases {
		if depth := getDepth(c.Num); depth != c.Res {
			t.Fatalf("num %d, expected %d but found %d", c.Num, c.Res, depth)
		}
	}
}

func TestNextPowerOfTwo(t *testing.T) {
	cases := []struct {
		Num, Res uint64
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{3, 4},
		{4, 4},
		{5, 8},
		{6, 8},
		{7, 8},
		{8, 8},
		{9, 16},
		{10, 16},
		{11, 16},
		{13, 16},
		{1<<32 + 1, 1 << 33},
		{1<<40 + 1, 1 << 41},
	}
	for _, c := range cases {
		if next := nextPowerOfTwo(c.Num); uint64(next) != c.Res {
			t.Fatalf("num %d, expected %d but found %d", c.Num, c.Res, next)
		}
	}
}

func TestMerkleizeLimitAbove32Bits(t *testing.T) {
	// One chunk under a limit of 2^32 + 1 chunks sits in a tree of depth 33.
	limit := uint64(1<<32 + 1)
	leaf := make([]byte, 32)
	leaf[0] = 0x01

	expected := leaf
	for i := 0; i < 33; i++ {
		sum := sha256.Sum256(append(append([]byte{}, expected...), zeroHashes[i][:]...))
		expected = sum[:]
	}
	length := make([]byte, 32)
	length[0] = 0x01
	sum := sha256.Sum256(append(append([]byte{}, expected...), length...))
	expected = sum[:]

	h := NewHasher()
	indx := h.Index()
	h.AppendBytes32(leaf)
	h.MerkleizeWithMixin(indx, 1, limit)
	if !bytes.Equal(h.Hash(), expected) {
		t.Fatalf("expected %x but found %x", expected, h.Hash())
	}
}

func TestHashGoHashTree(t *testing.T) {

	a := make([]byte, 32)
	b := make([]byte, 32)
	a[0] = 1
	b[0] = 2

	buf := []byte{}
	buf = append(buf, a...)
	buf = append(buf, b...)

	gohashtree.HashByteSlice(buf, buf)

	fmt.Println(buf)
}
