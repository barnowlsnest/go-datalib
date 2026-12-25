package ring

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/barnowlsnest/go-datalib/v5/pkg/lru"
)

// Each benchmark runs the same work on the ring and on pkg/lru with sequential
// IDs. Compare them with:
//
//	go test -run '^$' -bench . -benchmem -count 10 ./pkg/ring | tee bench.txt
//	benchstat -col /impl bench.txt
const (
	benchCapacity = 4096
	benchBatch    = 64
)

// cache is what Ring and lru.LRU have in common.
type cache interface {
	Put(id uint64, value *uint64)
	Get(id uint64) (*uint64, error)
	GetRange(from, to uint64, dst []*uint64) ([]*uint64, error)
	DeleteRange(from, to uint64)
}

var implementations = []struct {
	name string
	make func() cache
}{
	{name: "impl=lru", make: func() cache { return lru.New[uint64](benchCapacity) }},
	{name: "impl=ring", make: func() cache { return New[uint64](benchCapacity) }},
}

func filled(c cache) cache {
	for id := range uint64(benchCapacity) {
		c.Put(id, new(id))
	}

	return c
}

func BenchmarkPut(b *testing.B) {
	for _, impl := range implementations {
		b.Run(impl.name, func(b *testing.B) {
			c := filled(impl.make())
			value := new(uint64)
			id := uint64(benchCapacity)
			b.ReportAllocs()
			for b.Loop() {
				c.Put(id, value)
				id++
			}
		})
	}
}

// BenchmarkPutBatch stores 64 consecutive IDs per op: one Put per ID for the
// LRU, which has no batch insert, and one PutRange for the ring.
func BenchmarkPutBatch(b *testing.B) {
	values := make([]*uint64, benchBatch)
	for i := range values {
		values[i] = new(uint64)
	}

	b.Run("impl=lru", func(b *testing.B) {
		c := lru.New[uint64](benchCapacity)
		filled(c)
		id := uint64(benchCapacity)
		b.ReportAllocs()
		for b.Loop() {
			for _, value := range values {
				c.Put(id, value)
				id++
			}
		}
	})
	b.Run("impl=ring", func(b *testing.B) {
		c := New[uint64](benchCapacity)
		filled(c)
		id := uint64(benchCapacity)
		b.ReportAllocs()
		for b.Loop() {
			c.PutRange(id, values)
			id += benchBatch
		}
	})
}

func BenchmarkGet(b *testing.B) {
	for _, impl := range implementations {
		b.Run(impl.name, func(b *testing.B) {
			c := filled(impl.make())
			var id uint64
			b.ReportAllocs()
			for b.Loop() {
				_, _ = c.Get(id % benchCapacity)
				id++
			}
		})
	}
}

func BenchmarkGetRange(b *testing.B) {
	for _, impl := range implementations {
		b.Run(impl.name, func(b *testing.B) {
			c := filled(impl.make())
			dst := make([]*uint64, 0, benchBatch)
			var from uint64
			b.ReportAllocs()
			for b.Loop() {
				dst, _ = c.GetRange(from, from+benchBatch-1, dst[:0])
				from = (from + benchBatch) % benchCapacity
			}
		})
	}
}

func BenchmarkGetRangeParallel(b *testing.B) {
	for _, impl := range implementations {
		b.Run(impl.name, func(b *testing.B) {
			c := filled(impl.make())
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				dst := make([]*uint64, 0, benchBatch)
				var from uint64
				for pb.Next() {
					dst, _ = c.GetRange(from, from+benchBatch-1, dst[:0])
					from = (from + benchBatch) % benchCapacity
				}
			})
		})
	}
}

// BenchmarkGetRangeWhileWriting reads the newest 64 entries from every CPU
// while one goroutine keeps adding entries. It reports the values each read
// returned, since a read that misses is cheap.
func BenchmarkGetRangeWhileWriting(b *testing.B) {
	for _, impl := range implementations {
		b.Run(impl.name, func(b *testing.B) {
			c := filled(impl.make())
			var (
				newest atomic.Uint64
				found  atomic.Uint64
				stop   atomic.Bool
				wg     sync.WaitGroup
			)
			newest.Store(benchCapacity - 1)
			wg.Go(func() {
				value := new(uint64)
				for id := uint64(benchCapacity); !stop.Load(); id++ {
					c.Put(id, value)
					newest.Store(id)
				}
			})

			b.RunParallel(func(pb *testing.PB) {
				dst := make([]*uint64, 0, benchBatch)
				var values uint64
				for pb.Next() {
					to := newest.Load()
					dst, _ = c.GetRange(to-benchBatch+1, to, dst[:0])
					values += uint64(len(dst))
				}
				found.Add(values)
			})
			stop.Store(true)
			wg.Wait()
			b.ReportMetric(float64(found.Load())/float64(b.N), "values/op")
		})
	}
}

// BenchmarkDeleteRange deletes the oldest 64 entries and puts them back.
func BenchmarkDeleteRange(b *testing.B) {
	for _, impl := range implementations {
		b.Run(impl.name, func(b *testing.B) {
			c := filled(impl.make())
			value := new(uint64)
			b.ReportAllocs()
			for b.Loop() {
				c.DeleteRange(0, benchBatch-1)
				for id := range uint64(benchBatch) {
					c.Put(id, value)
				}
			}
		})
	}
}

// BenchmarkMemory reports the bytes a full cache keeps per entry, without the
// values. Its ns/op is the time to build and fill one.
func BenchmarkMemory(b *testing.B) {
	for _, impl := range implementations {
		b.Run(impl.name, func(b *testing.B) {
			const caches = 16
			value := new(uint64)
			kept := make([]cache, caches)
			var perEntry float64
			for b.Loop() {
				clear(kept)
				before := heapInUse()
				for i := range kept {
					kept[i] = impl.make()
					for id := range uint64(benchCapacity) {
						kept[i].Put(id, value)
					}
				}
				perEntry = float64(heapInUse()-before) / caches / benchCapacity
			}
			b.ReportMetric(perEntry, "heapB/entry")
			runtime.KeepAlive(kept)
		})
	}
}

func heapInUse() uint64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)

	return stats.HeapAlloc
}
