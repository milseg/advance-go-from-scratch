package bloomfilter

import (
	"fmt"
	"testing"
)

func TestBloomFilter_BasicMembership(t *testing.T) {
	bf := NewBloomFilter()

	insertedMembers := []string{
		"user:1001",
		"session:xyz789",
		"192.168.1.1",
		"order:99482",
		"milton@example.com",
	}

	nonMembers := []string{
		"user:9999",
		"session:abc000",
		"10.0.0.1",
		"order:00001",
		"random_token_not_added",
	}

	// Verify initially empty
	for _, m := range insertedMembers {
		if bf.IsMember(m) {
			t.Errorf("expected member %q to not be present in a fresh filter", m)
		}
	}

	// Insert items
	for _, m := range insertedMembers {
		bf.Add(m)
	}

	// All added elements must return true (zero false negatives)
	for _, m := range insertedMembers {
		if !bf.IsMember(m) {
			t.Errorf("expected member %q to be present, but got false (false negative)", m)
		}
	}

	// Check non-members (low probability of false positives given low load)
	for _, m := range nonMembers {
		if bf.IsMember(m) {
			t.Logf("informational: member %q returned true (false positive collision)", m)
		}
	}
}

func TestBloomFilter_BitOperations(t *testing.T) {
	bf := NewBloomFilter()
	m := "test-key"

	i1, i2, i3 := bf.hashIndices(m)

	// Ensure indices fall within the 1024-bit bounds
	indices := []uint64{i1, i2, i3}
	for idxNum, idx := range indices {
		if idx >= bitArraySize {
			t.Fatalf("hash index %d (%d) out of range [0, %d)", idxNum+1, idx, bitArraySize)
		}
	}

	// Add member and check bit array words directly
	bf.Add(m)

	for _, idx := range indices {
		wordIdx := idx / 64
		bitOffset := idx % 64
		mask := uint64(1) << bitOffset

		if (bf.bits[wordIdx] & mask) == 0 {
			t.Errorf("bit %d (word %d, offset %d) was expected to be set to 1", idx, wordIdx, bitOffset)
		}
	}
}

func BenchmarkBloomFilter(b *testing.B) {
	bf := NewBloomFilter()

	for i := 0; i < 50; i++ {
		bf.Add(fmt.Sprintf("seed-item-%d", i))
	}

	b.Run("Add", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			bf.Add(fmt.Sprintf("bench-item-%d", i))
		}
	})

	b.Run("IsMember", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = bf.IsMember("seed-item-25")
		}
	})
}
