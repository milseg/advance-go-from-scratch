// A didactic Bloom filter for string blacklists (IPs, URLs, domains, email addresses, and so on).
// Not a member --> certainly not in the blacklist.
// Is a member --> probably in the blacklist (accepts false positives as a tradeoff for huge memory savings).
// Learn: Go bit manipulation and membership-check optimization.
package bloomfilter

import (
	"hash/fnv"
)

// BloomFilter uses a fixed-size bit array represented by an array of uint64.
// For demonstration purposes, we use a 1024-bit filter (16 * 64 bits).
const (
	bitArraySize uint64 = 1024
	numWords            = bitArraySize / 64
)

type BloomFilter struct {
	// bits array initialized with zeroes (16 words of 64 bits = 1024 bits)
	bits [numWords]uint64
}

// NewBloomFilter creates and returns an initialized BloomFilter.
func NewBloomFilter() *BloomFilter {
	return &BloomFilter{}
}

// hashIndices generates k distinct bit indices using double hashing (Kirsch-Mitzenmacher technique).
// It combines FNV-1a 64-bit hash with a secondary variation to simulate multiple independent hashes.
func (bl *BloomFilter) hashIndices(m string) (uint64, uint64, uint64) {
	h := fnv.New64a()
	h.Write([]byte(m))
	hash1 := h.Sum64()

	// Secondary hash using a multiplier and constant offset
	hash2 := (hash1 * 0x5bd1e995) ^ 0xdeadbeef

	// Generate 3 hash positions mapped within the [0, bitArraySize) range
	idx1 := hash1 % bitArraySize
	idx2 := (hash1 + hash2) % bitArraySize
	idx3 := (hash1 + 2*hash2) % bitArraySize

	return idx1, idx2, idx3
}

// setBit flips the bit at the specified absolute bit index to 1.
func (bl *BloomFilter) setBit(idx uint64) {
	wordIndex := idx / 64
	bitOffset := idx % 64
	bl.bits[wordIndex] |= (1 << bitOffset)
}

// getBit checks if the bit at the specified absolute bit index is 1.
func (bl *BloomFilter) getBit(idx uint64) bool {
	wordIndex := idx / 64
	bitOffset := idx % 64
	return (bl.bits[wordIndex] & (1 << bitOffset)) != 0
}

// Add uses bit manipulation to flip the corresponding bits in bl to 1.
func (bl *BloomFilter) Add(m string) {
	i1, i2, i3 := bl.hashIndices(m)
	bl.setBit(i1)
	bl.setBit(i2)
	bl.setBit(i3)
}

// IsMember uses bit operations to verify that all corresponding bits in bl are 1.
// Returns true if the member might be present, false if it is definitely not.
func (bl *BloomFilter) IsMember(m string) bool {
	i1, i2, i3 := bl.hashIndices(m)
	return bl.getBit(i1) && bl.getBit(i2) && bl.getBit(i3)
}
