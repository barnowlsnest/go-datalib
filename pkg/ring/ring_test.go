package ring

import (
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"weak"

	"github.com/stretchr/testify/suite"
)

type RingTestSuite struct {
	suite.Suite
}

// valuesOf returns one value per ID, each equal to its ID.
func valuesOf(ids ...uint64) []*uint64 {
	values := make([]*uint64, 0, len(ids))
	for _, id := range ids {
		values = append(values, new(id))
	}

	return values
}

// deref turns values back into the IDs they were made from.
func deref(values []*uint64) []uint64 {
	ids := make([]uint64, 0, len(values))
	for _, value := range values {
		ids = append(ids, *value)
	}

	return ids
}

func putAll(cache *Ring[uint64], ids ...uint64) {
	for _, id := range ids {
		cache.Put(id, new(id))
	}
}

// held returns which of the IDs 0 through last the cache holds.
func held(cache *Ring[uint64], last uint64) []uint64 {
	ids := make([]uint64, 0)
	for id := range last + 1 {
		if _, err := cache.Get(id); err == nil {
			ids = append(ids, id)
		}
	}

	return ids
}

func (s *RingTestSuite) TestNew_DefaultsCapacityWhenNonPositive() {
	s.Require().Len(New[int](0).slots, defaultCapacity)
	s.Require().Len(New[int](-5).slots, defaultCapacity)
	s.Require().Len(New[int](7).slots, 7)
}

func (s *RingTestSuite) TestPut() {
	testCases := []struct {
		name     string
		puts     []uint64
		expected []uint64
	}{
		{name: "below capacity keeps all", puts: []uint64{1, 2, 3}, expected: []uint64{1, 2, 3}},
		{name: "past capacity drops the oldest", puts: []uint64{1, 2, 3, 4, 5, 6}, expected: []uint64{3, 4, 5, 6}},
		{name: "ID zero is a valid ID", puts: []uint64{0, 1}, expected: []uint64{0, 1}},
		{name: "older ID never replaces a newer one", puts: []uint64{5, 1}, expected: []uint64{5}},
		{name: "older ID fills an empty slot", puts: []uint64{5, 2}, expected: []uint64{2, 5}},
		{name: "same ID counts once", puts: []uint64{2, 2, 2}, expected: []uint64{2}},
		{name: "jump over IDs replaces only its slot", puts: []uint64{1, 2, 3, 4, 9}, expected: []uint64{2, 3, 4, 9}},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			cache := New[uint64](4)

			putAll(cache, tc.puts...)

			s.Require().Equal(tc.expected, held(cache, 10))
			s.Require().Equal(len(tc.expected), cache.Len())
		})
	}
}

func (s *RingTestSuite) TestPut_SameIDUpdatesValue() {
	cache := New[string](4)

	cache.Put(1, new("old"))
	cache.Put(1, new("new"))
	actual, err := cache.Get(1)

	s.Require().NoError(err)
	s.Require().Equal("new", *actual)
}

func (s *RingTestSuite) TestPut_NilValueIsIgnored() {
	cache := New[uint64](4)
	cache.Put(1, new(uint64(1)))

	cache.Put(1, nil)
	cache.Put(2, nil)
	cache.Put(5, nil)

	s.Require().Equal([]uint64{1}, held(cache, 10))
	s.Require().Equal(1, cache.Len())
}

func (s *RingTestSuite) TestPutRange() {
	testCases := []struct {
		name     string
		before   []uint64
		first    uint64
		values   []*uint64
		expected []uint64
	}{
		{name: "empty batch", before: []uint64{1}, first: 2, expected: []uint64{1}},
		{name: "consecutive IDs", first: 1, values: valuesOf(1, 2, 3), expected: []uint64{1, 2, 3}},
		{name: "wraps around the slots", before: []uint64{1, 2, 3}, first: 4, values: valuesOf(4, 5), expected: []uint64{2, 3, 4, 5}},
		{name: "longer than capacity keeps the newest", first: 1, values: valuesOf(1, 2, 3, 4, 5, 6), expected: []uint64{3, 4, 5, 6}},
		{name: "older batch keeps newer entries", before: []uint64{6, 7}, first: 1, values: valuesOf(1, 2, 3, 4), expected: []uint64{1, 4, 6, 7}},
		{name: "nil value is skipped", first: 1, values: []*uint64{new(uint64(1)), nil, new(uint64(3))}, expected: []uint64{1, 3}},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			cache := New[uint64](4)
			putAll(cache, tc.before...)

			cache.PutRange(tc.first, tc.values)

			s.Require().Equal(tc.expected, held(cache, 10))
			s.Require().Equal(len(tc.expected), cache.Len())
		})
	}
}

func (s *RingTestSuite) TestPutRange_StopsAtLargestID() {
	cache := New[uint64](4)

	cache.PutRange(math.MaxUint64-1, valuesOf(math.MaxUint64-1, math.MaxUint64, 0, 1))

	actual, err := cache.GetRange(math.MaxUint64-1, math.MaxUint64, nil)
	s.Require().NoError(err)
	s.Require().Equal([]uint64{math.MaxUint64 - 1, math.MaxUint64}, deref(actual))
	s.Require().Equal(2, cache.Len())
}

func (s *RingTestSuite) TestGet_MissReturnsError() {
	cache := New[uint64](4)
	putAll(cache, 5)

	testCases := []struct {
		name string
		id   uint64
	}{
		{name: "empty slot", id: 2},
		{name: "ID zero in an empty slot", id: 0},
		{name: "older ID in the same slot", id: 1},
		{name: "newer ID in the same slot", id: 9},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			actual, err := cache.Get(tc.id)

			s.Require().Nil(actual)
			s.Require().ErrorIs(err, ErrCacheMiss)
		})
	}
}

func (s *RingTestSuite) TestGetRange() {
	testCases := []struct {
		name        string
		ids         []uint64
		dst         []*uint64
		from        uint64
		to          uint64
		expected    []uint64
		expectedErr error
	}{
		{name: "all IDs held", ids: []uint64{1, 2, 3, 4}, from: 1, to: 4, expected: []uint64{1, 2, 3, 4}},
		{name: "single ID", ids: []uint64{7}, from: 7, to: 7, expected: []uint64{7}},
		{name: "wraps around the slots", ids: []uint64{6, 7, 8, 9, 10}, from: 6, to: 10, expected: []uint64{6, 7, 8, 9, 10}},
		{name: "appends to dst", ids: []uint64{1, 2}, dst: valuesOf(100), from: 1, to: 2, expected: []uint64{100, 1, 2}},
		{name: "from above to", ids: []uint64{1, 2}, from: 2, to: 1, expected: []uint64{}},
		{name: "empty cache", from: 1, to: 3, expected: []uint64{}, expectedErr: ErrCacheMiss},
		{
			name: "gap returns the prefix", ids: []uint64{1, 2, 4}, from: 1, to: 4,
			expected: []uint64{1, 2}, expectedErr: ErrCacheMiss,
		},
		{
			name: "first ID already replaced", ids: []uint64{1, 2, 9}, from: 1, to: 2,
			expected: []uint64{}, expectedErr: ErrCacheMiss,
		},
		{
			name: "wider than capacity stops at the newest", ids: []uint64{1, 2, 3, 4, 5, 6, 7, 8}, from: 1, to: 100,
			expected: []uint64{1, 2, 3, 4, 5, 6, 7, 8}, expectedErr: ErrCacheMiss,
		},
		{
			name: "range ending at the largest ID", ids: []uint64{math.MaxUint64 - 1, math.MaxUint64},
			from: math.MaxUint64 - 1, to: math.MaxUint64, expected: []uint64{math.MaxUint64 - 1, math.MaxUint64},
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			cache := New[uint64](8)
			putAll(cache, tc.ids...)

			actual, err := cache.GetRange(tc.from, tc.to, tc.dst)

			s.Require().ErrorIs(err, tc.expectedErr)
			s.Require().Equal(tc.expected, deref(actual))
		})
	}
}

func (s *RingTestSuite) TestGetRange_ReadsDoNotKeepOldEntries() {
	cache := New[uint64](3)
	putAll(cache, 1, 2, 3)

	_, err := cache.GetRange(1, 2, nil)
	s.Require().NoError(err)
	putAll(cache, 4)

	s.Require().Equal([]uint64{2, 3, 4}, held(cache, 10))
}

func (s *RingTestSuite) TestGetRange_ReusedDstDoesNotAllocate() {
	cache := New[uint64](8)
	putAll(cache, 1, 2, 3, 4)
	dst := make([]*uint64, 0, 4)

	allocs := testing.AllocsPerRun(100, func() {
		dst, _ = cache.GetRange(1, 4, dst[:0])
	})

	s.Require().Zero(allocs)
}

func (s *RingTestSuite) TestDeleteRange() {
	testCases := []struct {
		name     string
		from     uint64
		to       uint64
		expected []uint64
	}{
		{name: "prefix", from: 1, to: 6, expected: []uint64{7, 8}},
		{name: "middle", from: 6, to: 7, expected: []uint64{5, 8}},
		{name: "single ID", from: 5, to: 5, expected: []uint64{6, 7, 8}},
		{name: "older IDs in the same slots", from: 1, to: 3, expected: []uint64{5, 6, 7, 8}},
		{name: "newer IDs in the same slots", from: 9, to: 11, expected: []uint64{5, 6, 7, 8}},
		{name: "wider than capacity", from: 0, to: 7, expected: []uint64{8}},
		{name: "every ID", from: 0, to: math.MaxUint64, expected: []uint64{}},
		{name: "narrow range ending at the largest ID", from: math.MaxUint64 - 1, to: math.MaxUint64, expected: []uint64{5, 6, 7, 8}},
		{name: "from above to", from: 8, to: 5, expected: []uint64{5, 6, 7, 8}},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			cache := New[uint64](4)
			putAll(cache, 5, 6, 7, 8)

			cache.DeleteRange(tc.from, tc.to)

			s.Require().Equal(tc.expected, held(cache, 12))
			s.Require().Equal(len(tc.expected), cache.Len())
		})
	}
}

func (s *RingTestSuite) TestDeleteRange_FreesSlotForOlderID() {
	cache := New[uint64](4)
	putAll(cache, 5)

	cache.DeleteRange(5, 5)
	putAll(cache, 1)

	s.Require().Equal([]uint64{1}, held(cache, 10))
}

func (s *RingTestSuite) TestClear() {
	cache := New[uint64](4)
	cache.Clear()
	s.Require().Zero(cache.Len())
	putAll(cache, 5, 6, 7, 8)

	cache.Clear()

	s.Require().Zero(cache.Len())
	s.Require().Empty(held(cache, 10))

	putAll(cache, 1, 2, 3, 4, 5)
	s.Require().Equal([]uint64{2, 3, 4, 5}, held(cache, 10))
}

// Removed values must not stay reachable through the slots.
func (s *RingTestSuite) TestRemovedValuesAreCollected() {
	type payload [1 << 10]byte

	// The value is created here so that only the cache refers to it.
	putNew := func(cache *Ring[payload], id uint64) weak.Pointer[payload] {
		value := new(payload)
		cache.Put(id, value)

		return weak.Make(value)
	}

	testCases := []struct {
		name   string
		remove func(cache *Ring[payload])
	}{
		{name: "replaced", remove: func(cache *Ring[payload]) { cache.Put(5, new(payload)) }},
		{name: "narrow DeleteRange", remove: func(cache *Ring[payload]) { cache.DeleteRange(1, 1) }},
		{name: "wide DeleteRange", remove: func(cache *Ring[payload]) { cache.DeleteRange(0, 100) }},
		{name: "Clear", remove: func(cache *Ring[payload]) { cache.Clear() }},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			cache := New[payload](4)
			ref := putNew(cache, 1)
			runtime.GC()
			s.Require().NotNil(ref.Value())

			tc.remove(cache)
			runtime.GC()

			s.Require().Nil(ref.Value())
			runtime.KeepAlive(cache)
		})
	}
}

// model is the ring's contract written the slow way: a map from ID to value,
// where IDs that share a slot exclude each other and the newest one wins.
type model struct {
	entries  map[uint64]*uint64
	capacity uint64
}

func (m *model) put(id uint64, value *uint64) {
	for other := range m.entries {
		if other%m.capacity != id%m.capacity || other == id {
			continue
		}
		if other > id {
			return
		}
		delete(m.entries, other)
	}
	m.entries[id] = value
}

func (m *model) deleteRange(from, to uint64) {
	for id := range m.entries {
		if id >= from && id <= to {
			delete(m.entries, id)
		}
	}
}

func (s *RingTestSuite) TestMatchesModelOverRandomOperations() {
	const (
		maxID      = 60
		operations = 300
	)

	for _, capacity := range []int{1, 2, 7, 16, 100} {
		for seed := range uint64(10) {
			rnd := rand.New(rand.NewPCG(seed, uint64(capacity)))
			cache := New[uint64](capacity)
			reference := &model{entries: make(map[uint64]*uint64), capacity: uint64(capacity)}

			for op := range operations {
				id := rnd.Uint64N(maxID)
				switch choice := rnd.IntN(100); {
				case choice < 60:
					value := new(id)
					cache.Put(id, value)
					reference.put(id, value)
				case choice < 85:
					values := make([]*uint64, rnd.IntN(12))
					for i := range values {
						values[i] = new(id + uint64(i))
						reference.put(id+uint64(i), values[i])
					}
					cache.PutRange(id, values)
				case choice < 98:
					to := id + rnd.Uint64N(20)
					cache.DeleteRange(id, to)
					reference.deleteRange(id, to)
				default:
					cache.Clear()
					clear(reference.entries)
				}

				s.Require().Equal(len(reference.entries), cache.Len(), "capacity %d seed %d op %d", capacity, seed, op)
				for id := range uint64(maxID + 12) {
					actual, err := cache.Get(id)
					expected, ok := reference.entries[id]
					if ok != (err == nil) || actual != expected {
						s.Require().Failf("cache differs from model", "capacity %d seed %d op %d id %d", capacity, seed, op, id)
					}
				}
			}
		}
	}
}

// Run with -race. Every value equals its ID, so a read that mixes up slots or
// sees a half-written one shows as a wrong value.
func (s *RingTestSuite) TestConcurrentUse() {
	const (
		capacity = 64
		batch    = 8
		lastID   = 20_000
		readers  = 8
	)

	cache := New[uint64](capacity)
	var (
		newest atomic.Uint64
		wrong  atomic.Uint64
		read   atomic.Uint64
		wg     sync.WaitGroup
	)

	wg.Go(func() {
		for first := uint64(1); first <= lastID; first += batch {
			values := make([]*uint64, batch)
			for i := range values {
				values[i] = new(first + uint64(i))
			}
			cache.PutRange(first, values)
			newest.Store(first + batch - 1)
		}
	})
	wg.Go(func() {
		for newest.Load() < lastID {
			last := newest.Load()
			cache.Put(last/2, new(last/2))
			cache.DeleteRange(0, last/2)
			_ = cache.Len()
			runtime.Gosched()
		}
	})
	for range readers {
		wg.Go(func() {
			dst := make([]*uint64, 0, capacity)
			for newest.Load() < lastID {
				to := newest.Load()
				from := to - min(to, capacity/2)
				dst, _ = cache.GetRange(from, to, dst[:0])
				for i, value := range dst {
					if *value != from+uint64(i) {
						wrong.Add(1)
					}
				}
				read.Add(uint64(len(dst)))
			}
		})
	}
	wg.Wait()

	s.Require().Zero(wrong.Load())
	s.Require().NotZero(read.Load())

	last := newest.Load()
	actual, err := cache.GetRange(last-capacity+1, last, nil)
	s.Require().NoError(err)
	s.Require().Len(actual, capacity)
	s.Require().Equal(capacity, cache.Len())
}

func TestRingTestSuite(t *testing.T) {
	suite.Run(t, new(RingTestSuite))
}
