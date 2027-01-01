package ssz

import (
	"encoding/hex"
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
	}
	for _, c := range cases {
		if next := nextPowerOfTwo(c.Num); uint64(next) != c.Res {
			t.Fatalf("num %d, expected %d but found %d", c.Num, c.Res, next)
		}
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

func TestMerkleizeVectorPartialChunk(t *testing.T) {
	// A fixed-size vector of basic values is packed into 32-byte chunks and
	// the last chunk is right-padded with zeros before merkleization.
	cases := []struct {
		name   string
		append func(h *Hasher)
		root   string
	}{
		{
			// Vector[uint64, 9]: two full chunks and 8 bytes
			"uint64 x 9",
			func(h *Hasher) {
				for i := uint64(1); i <= 9; i++ {
					h.AppendUint64(i)
				}
			},
			"7b0a7b9b36024174ef6cbf7de0228f6b1075c0897d01e518dc0b846992f95ba1",
		},
		{
			// Vector[uint64, 9]: differs from the case above in the last element
			"uint64 x 9, last element 0xdead",
			func(h *Hasher) {
				for i := uint64(1); i <= 8; i++ {
					h.AppendUint64(i)
				}
				h.AppendUint64(0xdead)
			},
			"3d1c2b4feca00f0a90d1ed0d0f18f39641dda9043ae12a36e4dd80249c3384f2",
		},
		{
			// Vector[uint16, 3]: 6 bytes, less than one chunk
			"uint16 x 3",
			func(h *Hasher) {
				for i := uint16(1); i <= 3; i++ {
					h.AppendUint16(i)
				}
			},
			"0100020003000000000000000000000000000000000000000000000000000000",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// same calls as the generated HashTreeRootWith of a vector field
			h := NewHasher()
			indx := h.Index()
			c.append(h)
			h.Merkleize(indx)

			root, err := h.HashRoot()
			if err != nil {
				t.Fatal(err)
			}
			if got := hex.EncodeToString(root[:]); got != c.root {
				t.Fatalf("expected %s but found %s", c.root, got)
			}
		})
	}
}
