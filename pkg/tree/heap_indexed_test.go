package tree

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"
)

type indexedItem struct {
	value int
	index int
}

// IndexedHeapTestSuite tests removal from any place in a heap
type IndexedHeapTestSuite struct {
	suite.Suite
}

func TestIndexedHeapTestSuite(t *testing.T) {
	suite.Run(t, new(IndexedHeapTestSuite))
}

func newIndexed() *Heap[*indexedItem] {
	return NewIndexedHeap(
		func(a, b *indexedItem) bool { return a.value < b.value },
		func(item *indexedItem, i int) { item.index = i },
	)
}

// requireValid checks that every element knows its index and that none is
// above a smaller one.
func (s *IndexedHeapTestSuite) requireValid(h *Heap[*indexedItem]) {
	s.T().Helper()

	for i, item := range h.data {
		s.Require().Equal(i, item.index)
		if i > 0 {
			s.Require().LessOrEqual(h.data[parent(i)].value, item.value)
		}
	}
}

// Every element is removed from a heap of its own, so each index is covered,
// also those whose replacement has to move up instead of down.
func (s *IndexedHeapTestSuite) TestRemove_EveryIndex() {
	values := []int{1, 10, 2, 11, 12, 3, 4, 13, 14, 15, 16, 5}
	for i := range values {
		h := newIndexed()
		for _, v := range values {
			h.Push(&indexedItem{value: v})
		}
		target := h.data[i]

		actual, ok := h.Remove(i)
		s.Require().True(ok)
		s.Require().Same(target, actual)
		s.Require().Equal(-1, target.index)
		s.Require().Equal(len(values)-1, h.Size())
		s.requireValid(h)
	}
}

func (s *IndexedHeapTestSuite) TestRemove_NoSuchIndex() {
	h := newIndexed()
	_, ok := h.Remove(0)
	s.Require().False(ok)

	h.Push(&indexedItem{value: 1})
	for _, i := range []int{-1, 1} {
		actual, ok := h.Remove(i)
		s.Require().False(ok)
		s.Require().Nil(actual)
	}
	s.Require().Equal(1, h.Size())
}

func (s *IndexedHeapTestSuite) TestRemove_DropsReference() {
	h := newIndexed()
	h.Push(&indexedItem{value: 1})
	h.Push(&indexedItem{value: 2})
	h.Remove(0)
	s.Require().Nil(h.data[:2][1])
}

// Remove also works on a heap without indexes.
func (s *IndexedHeapTestSuite) TestRemove_PlainHeap() {
	h := HeapFromSlice([]int{4, 2, 3, 1}, func(a, b int) bool { return a < b })
	i := slices.Index(h.ToSlice(), 2)
	actual, ok := h.Remove(i)
	s.Require().True(ok)
	s.Require().Equal(2, actual)

	for _, expected := range []int{1, 3, 4} {
		actual, ok = h.Pop()
		s.Require().True(ok)
		s.Require().Equal(expected, actual)
	}
}

func (s *IndexedHeapTestSuite) TestPopAndClear_ResetIndex() {
	h := newIndexed()
	items := []*indexedItem{{value: 1}, {value: 2}, {value: 3}}
	for _, item := range items {
		h.Push(item)
	}

	h.Pop()
	s.Require().Equal(-1, items[0].index)
	s.requireValid(h)
	h.Clear()
	s.Require().Equal(-1, items[1].index)
	s.Require().Equal(-1, items[2].index)
	s.Require().True(h.IsEmpty())
}

// Random pushes, pops and removals, with many equal values, always agree with a
// plain list.
func (s *IndexedHeapTestSuite) TestRandom() {
	rnd := rand.New(rand.NewPCG(1, 2))
	h := newIndexed()
	var items []*indexedItem
	drop := func(item *indexedItem) {
		s.Require().Equal(-1, item.index)
		i := slices.Index(items, item)
		s.Require().NotEqual(-1, i)
		items = slices.Delete(items, i, i+1)
	}

	for range 5000 {
		switch op := rnd.IntN(5); {
		case op < 2 || len(items) == 0:
			item := &indexedItem{value: rnd.IntN(50)}
			items = append(items, item)
			h.Push(item)
		case op == 2:
			smallest := slices.MinFunc(items, func(a, b *indexedItem) int { return a.value - b.value })
			actual, ok := h.Pop()
			s.Require().True(ok)
			s.Require().Equal(smallest.value, actual.value)
			drop(actual)
		default:
			item := items[rnd.IntN(len(items))]
			actual, ok := h.Remove(item.index)
			s.Require().True(ok)
			s.Require().Same(item, actual)
			drop(item)
		}
		s.Require().Equal(len(items), h.Size())
		s.requireValid(h)
	}
}

func BenchmarkIndexedHeap_Remove(b *testing.B) {
	const size = 1024
	h := newIndexed()
	items := make([]*indexedItem, size)
	for i := range items {
		items[i] = &indexedItem{value: i * 7919 % size}
		h.Push(items[i])
	}

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		item := items[i%size]
		h.Remove(item.index)
		h.Push(item)
	}
}
