// A didactic implementation of consistent hashing
package consistenthashing


import (
	"fmt"
)

type ShardingKey struct {
	key int
	next *ShardingKey
}

type Server struct {
	key int
	sks *ShardingKey // sharding keys linked list
	next *Server
	prev *Server
}


type Ring struct {
	first *Server
}

func (r *Ring) AddShardingKey(k int) error {
	pos := r.first
	if pos == nil {
		return fmt.Errorf("invalid op Add sharding key %d to empty server list", k)
	}
	for ; pos != nil &&  pos.key < k; pos = pos.next {}

	if pos == nil {
		return fmt.Errorf("invalid op Server greater than %d not found", k)
	}

	if k == pos.key {
		return fmt.Errorf("conflicting server key %d", k)
	}
	sk := &ShardingKey{key: k}

	if pos.sks == nil || pos.sks.key > k {
		// Add to first position case
		sk.next = pos.sks
		pos.sks = sk
		return nil
	}

	if pos.sks.key == k {
		return fmt.Errorf("conflicting partition key %d", k)
	}
	x := pos.sks
	y := x.next
	for ; y != nil && y.key < k; y = x.next {
		x = x.next
	}

	if y != nil && y.key == k {
		return fmt.Errorf("conflicting partition key %d", k)
	}

	x.next = sk
	sk.next = y
	return nil
}


func (r *Ring) RemoveShardingKey(k int) error {
	pos := r.first
	if pos == nil {
		return fmt.Errorf("invalid op remove sharding key %d from empty server list", k)
	}
	for ; pos != nil && pos.key < k; pos = pos.next {}

	if pos == nil {
		// For the sake of simplicity it won't be added to the first node
		return fmt.Errorf("invalid op server greater than %d not found", k)
	}

	if k == pos.key {
		return fmt.Errorf("conflicting server key %d", k)
	}

	if pos.sks == nil || pos.sks.key > k {
		// Key not found
		return fmt.Errorf("sharding key %d not found", k)

	}

	if pos.sks.key == k {
		// Key found in the first position. Remove key and update first position
		aux := pos.sks
		pos.sks = pos.sks.next
		aux.next = nil
		return nil
	}
	x := pos.sks
	y := x.next
	for ; y != nil && y.key < k; y = x.next {
		x = x.next
	}

	if y != nil && y.key == k {
		// Key found. Remove it
		x.next = y.next
		y.next = nil
		return nil
	}

	return fmt.Errorf("sharding key %d not found", k)
}

func (r *Ring) RemoveServer(k int) error {
	pos := r.first
	if pos == nil {
		return fmt.Errorf("invalid op remove key %d from empty server list", k)
	}
	// Corner case: the first server is removed
	if pos.key == k {
		if pos.sks == nil {
			// No key transfer
			r.first = pos.next
			pos.next = nil
			pos.sks = nil
			pos.prev = nil
			if r.first != nil {
				r.first.prev = nil
			}
			return nil
		} else if pos.next == nil {
			return fmt.Errorf("no server remaining to receive sharding keys while removing server %d", k)
		} else {//pos.next != nil && (key transfer)
			last := pos.sks
			for ; last.next != nil; last = last.next {}
			// Key transfer
			last.next = pos.next.sks
			pos.next.sks = pos.sks

			// Remove server
			pos.next.prev = nil
			r.first = pos.next
			r.first.prev = nil

			// Ensure pos pointers are null to avoid referencing active memory (easier GC work?)
			pos.next = nil
			pos.sks = nil
			pos.prev = nil
			return nil
		}
	}
	for pos != nil && k > pos.key {
		pos = pos.next
	}
	if pos == nil || pos.key != k {
		return fmt.Errorf("key not found %d", k)
	}

	if pos.sks == nil {
		// No key transfers
		if pos.next != nil {
			pos.next.prev = pos.prev
		}
		pos.prev.next = pos.next
		// pos.sks = nil (implicit)
		pos.next = nil
		pos.prev = nil
		return nil
	}

	if pos.next == nil {
		// For the sake of simplicity, this implementation does not transfer removed tail server keys to the first server
		return fmt.Errorf("no server remaining to receive sharding keys while removing server %d", k)
	}

	last := pos.sks
	for ; last.next != nil; last = last.next {
	}

	// Transfer keys
	last.next = pos.next.sks
	pos.next.sks = pos.sks

	// Remove server
	pos.next.prev = pos.prev
	pos.prev.next = pos.next
	pos.sks = nil
	pos.prev = nil
	pos.next = nil

	return nil
}

func (r *Ring) AddServer(k int) error {
	s := Server{
		key: k,
	}
	if r.first == nil {
		r.first = &s
		return nil
	}
	pos := r.first
	for pos.key < k && pos.next != nil {
		pos = pos.next
	}

	if pos.key == k {
		return fmt.Errorf("duplicated key %d", k)
	}

	if pos.key < k {
		s.prev = pos
		pos.next = &s
		// No transfers: No sharding key exists after last server
		return nil
	}

	s.prev = pos.prev
	s.next = pos
	pos.prev = &s
	if s.prev != nil {
		s.prev.next = &s
	} else { // s.prev == nil (first node insertion)
		r.first = &s
	}

	if pos.sks == nil || pos.sks.key >= k {
		// No sharding key transfers
		return nil
	}

	// Find sharding key transfer slice
	prev, iter := pos.sks, pos.sks.next

	for iter != nil && iter.key < k {
		prev = iter
		iter = iter.next
	}
	prev.next = nil // End of new server sharding keys
	s.sks = pos.sks
	pos.sks = iter
	return nil
}
