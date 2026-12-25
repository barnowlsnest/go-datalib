package ring

import (
	"errors"
	"math"
	"sync"
)

// defaultCapacity is used when a non-positive capacity is supplied to New.
const defaultCapacity = 1024

// ErrCacheMiss is returned by Get and GetRange when a requested ID is not
// cached.
var ErrCacheMiss = errors.New("ring: cache miss")

type (
	// slot holds one entry. It is empty when value is nil. It keeps the ID
	// because many IDs map to the same slot, and a read must tell them apart.
	slot[T any] struct {
		value *T
		id    uint64
	}

	// Ring is a generic, thread-safe, fixed-size cache of the newest entries of
	// a sequence, keyed by uint64 ID.
	Ring[T any] struct {
		slots []slot[T]
		count int
		mux   sync.RWMutex
	}
)

// New creates a Ring with the given capacity. Its slots are allocated here, and
// storing entries allocates nothing more.
//
// A capacity less than or equal to zero falls back to defaultCapacity.
func New[T any](capacity int) *Ring[T] {
	if capacity <= 0 {
		capacity = defaultCapacity
	}

	return &Ring[T]{slots: make([]slot[T], capacity)}
}

// Put stores the value for id in the slot id maps to. It replaces an older ID
// there and updates the same ID, but does nothing when the slot holds a newer
// ID, so loading old entries while new ones arrive never drops a newer one.
//
// A nil value is ignored.
func (r *Ring[T]) Put(id uint64, value *T) {
	r.mux.Lock()
	defer r.mux.Unlock()

	r.put(r.index(id), id, value)
}

// PutRange stores values for consecutive IDs starting at first, each as Put
// would, under one lock acquisition. Values past the largest ID are ignored.
func (r *Ring[T]) PutRange(first uint64, values []*T) {
	r.mux.Lock()
	defer r.mux.Unlock()

	id, index := first, r.index(first)
	for _, value := range values {
		r.put(index, id, value)

		if id == math.MaxUint64 {
			return
		}

		id++
		index = r.next(index)
	}
}

// Get returns the value for id.
//
// It returns ErrCacheMiss if id is not cached.
func (r *Ring[T]) Get(id uint64) (*T, error) {
	r.mux.RLock()
	defer r.mux.RUnlock()

	held := r.slots[r.index(id)]
	if !held.holds(id) {
		return nil, ErrCacheMiss
	}

	return held.value, nil
}

// GetRange appends the values for the consecutive IDs from through to, in ID
// order, to dst and returns the extended slice.
//
// It stops at the first ID that is not cached and returns the values found
// before it together with ErrCacheMiss, so that ID is from plus the number of
// values added. A range with from above to appends nothing.
//
// The whole range is read under one shared lock acquisition.
func (r *Ring[T]) GetRange(from, to uint64, dst []*T) ([]*T, error) {
	if from > to {
		return dst, nil
	}

	r.mux.RLock()
	defer r.mux.RUnlock()

	index := r.index(from)
	for id := from; ; id++ {
		held := r.slots[index]
		if !held.holds(id) {
			return dst, ErrCacheMiss
		}

		dst = append(dst, held.value)

		// Checked here rather than in the loop condition so a range ending at
		// the largest ID stops instead of wrapping around to zero.
		if id == to {
			return dst, nil
		}

		index = r.next(index)
	}
}

// DeleteRange removes every cached entry whose ID is in from through to. A
// range with from above to removes nothing.
//
// It visits whichever is smaller, the IDs of the range or the slots, so its
// cost is bounded by the capacity however wide the range is.
func (r *Ring[T]) DeleteRange(from, to uint64) {
	if from > to {
		return
	}

	r.mux.Lock()
	defer r.mux.Unlock()

	// Fewer IDs than slots, so no slot is visited twice.
	if to-from < uint64(len(r.slots)) {
		index := r.index(from)
		for id := from; ; id++ {
			if r.slots[index].holds(id) {
				r.remove(index)
			}

			if id == to {
				return
			}

			index = r.next(index)
		}
	}

	for index, held := range r.slots {
		if held.value != nil && held.id >= from && held.id <= to {
			r.remove(index)
		}
	}
}

// Clear removes all entries, leaving the cache empty while preserving its
// capacity.
func (r *Ring[T]) Clear() {
	r.mux.Lock()
	defer r.mux.Unlock()

	clear(r.slots)
	r.count = 0
}

// Len returns the number of entries currently cached.
func (r *Ring[T]) Len() int {
	r.mux.RLock()
	defer r.mux.RUnlock()

	return r.count
}

// holds reports whether the slot holds the entry for id.
func (s slot[T]) holds(id uint64) bool {
	return s.value != nil && s.id == id
}

// index returns the slot id maps to.
func (r *Ring[T]) index(id uint64) int {
	return int(id % uint64(len(r.slots))) //nolint:gosec // less than len(r.slots), which is an int
}

// next returns the slot after index: the one the next ID maps to. Range
// operations step with it because it is cheaper than a division per ID.
func (r *Ring[T]) next(index int) int {
	index++
	if index == len(r.slots) {
		return 0
	}

	return index
}

// put stores value for id in the slot at index unless value is nil or the slot
// holds a newer ID.
//
// Callers must hold r.mux for writing.
func (r *Ring[T]) put(index int, id uint64, value *T) {
	if value == nil {
		return
	}

	held := &r.slots[index]
	if held.value == nil {
		r.count++
	} else if held.id > id {
		return
	}

	held.id, held.value = id, value
}

// remove empties the slot at index, dropping its reference to the value.
//
// Callers must hold r.mux for writing, and the slot must not be empty.
func (r *Ring[T]) remove(index int) {
	r.slots[index] = slot[T]{}
	r.count--
}
