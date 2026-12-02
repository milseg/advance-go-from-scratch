package consistenthashing

import (
	"fmt"
	"strings"
	"testing"
)

// PrintRing traverses the server list and their respective sharding keys,
// logging the current state directly to standard output.
func (r *Ring) PrintRing() {
	if r.first == nil {
		fmt.Println("Ring is empty.")
		return
	}

	fmt.Println("--- Current Ring State ---")
	for s := r.first; s != nil; s = s.next {
		var keys []string
		for k := s.sks; k != nil; k = k.next {
			keys = append(keys, fmt.Sprintf("%d", k.key))
		}

		keysFormatted := "none"
		if len(keys) > 0 {
			keysFormatted = strings.Join(keys, " -> ")
		}

		fmt.Printf("Server [%d] | Sharding Keys: [%s]\n", s.key, keysFormatted)
	}
	fmt.Println("--------------------------")
}

func TestRingOperations(t *testing.T) {
	ring := &Ring{}

	// Log initial state
	fmt.Println("\n[LOG] Initial state:")
	ring.PrintRing()

	// 1. Add servers to the ring
	serverKeys := []int{100, 50, 200, 150}
	for _, sk := range serverKeys {
		if err := ring.AddServer(sk); err != nil {
			t.Fatalf("Unexpected error adding server %d: %v", sk, err)
		}
	}

	// 2. Add sharding keys distributed across nodes
	// Note: Keys must be strictly smaller than the destination server key
	shardingKeys := []int{20, 45, 75, 90, 120, 140, 180}
	for _, k := range shardingKeys {
		if err := ring.AddShardingKey(k); err != nil {
			t.Fatalf("Unexpected error adding sharding key %d: %v", k, err)
		}
	}

	// Log state after additions
	fmt.Println("\n[LOG] After adding servers and keys:")
	ring.PrintRing()

	// 3. Remove sharding keys (testing head, middle, and tail of key lists)
	keysToRemove := []int{20, 90, 180}
	for _, k := range keysToRemove {
		if err := ring.RemoveShardingKey(k); err != nil {
			t.Fatalf("Unexpected error removing sharding key %d: %v", k, err)
		}
	}

	// 4. Remove a server (Server 100 has remaining key 75, which transfers to Server 150)
	if err := ring.RemoveServer(100); err != nil {
		t.Fatalf("Unexpected error removing server 100: %v", err)
	}

	// Log final state after all operations are applied
	fmt.Println("\n[LOG] After removals (final state):")
	ring.PrintRing()

	// Verify server ordering integrity: remaining servers should be 50, 150, 200
	expectedOrder := []int{50, 150, 200}
	idx := 0
	for curr := ring.first; curr != nil; curr = curr.next {
		if idx >= len(expectedOrder) {
			t.Fatalf("Found more servers than expected")
		}
		if curr.key != expectedOrder[idx] {
			t.Errorf("Server at index %d has key %d, expected %d", idx, curr.key, expectedOrder[idx])
		}
		idx++
	}

	if idx != len(expectedOrder) {
		t.Errorf("Expected %d servers, found %d", len(expectedOrder), idx)
	}
}
