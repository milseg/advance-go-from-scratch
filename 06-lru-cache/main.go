// Spec: https://leetcode.com/problems/lru-cache/

package lrucache

type LRUCache struct {
    cp int
    data map[int]int
    pos map[int]int
    q []int
}


func Constructor(capacity int) LRUCache {
    return LRUCache{
        cp: capacity,
        data: make(map[int]int),
        pos: make(map[int]int),
        q: make([]int, 0),
    }
}

// useKey updates the key position in the queue
func (this *LRUCache) useKey(key int) {
    kp := this.pos[key]
    this.q = append(this.q, key)
    this.q[kp] = -1
    this.pos[key] = len(this.q)-1
}

func (this *LRUCache) evict() {
    // Find the first valid position for removal
    idx := 0
    for ; idx < len(this.q); idx++ {
        if this.q[idx] >= 0 {
            break
        }
    }
    dk := this.q[idx]
    this.q[idx] = -1
    delete(this.pos, dk)
    delete(this.data, dk)
}

// addKey adds a new key
func (this *LRUCache) addKey(key, value int) {
    this.q = append(this.q, key)
    this.pos[key] = len(this.q)-1
    this.data[key] = value
}

func (this *LRUCache) Get(key int) int {
    v, ok := this.data[key]
    if !ok {
        return -1
    }
    this.useKey(key)
    return v
}


func (this *LRUCache) Put(key int, value int)  {
    _, ok := this.data[key]
    if !ok {
        if len(this.data) == this.cp {
            this.evict()
        }
        this.addKey(key, value)
        return
    }
    this.data[key] = value
    this.useKey(key)
}


/**
 * LRUCache object will be instantiated and called as such:
 * obj := Constructor(capacity);
 * param_1 := obj.Get(key);
 * obj.Put(key,value);
 */
