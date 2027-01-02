# go-datalib

[![Go Version](https://img.shields.io/badge/go-1.27+-blue.svg)](https://golang.org/doc/devel/release.html)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Coverage](https://img.shields.io/badge/coverage-95%25-brightgreen.svg)](https://github.com/barnowlsnest/go-datalib)
[![Go Reference](https://pkg.go.dev/badge/github.com/barnowlsnest/go-datalib/v5.svg)](https://pkg.go.dev/github.com/barnowlsnest/go-datalib/v5)

A dependency-light Go library of fundamental, generic data structures: linked lists,
stacks, queues, trees (BST, B-tree, heap, Fenwick, segment, multi-way), a DAG, LRU and
ring caches, a two-dimensional grid, and a sharded ID generator.

- **Generic** - built on Go generics and `cmp.Ordered`/`comparable` constraints, no `any` casting
- **Idiomatic iteration** - range-over-func via the standard library `iter` package
- **Well tested** - testify suites across every package, 80% coverage enforced in CI (currently ~95%)
- **Small surface** - only `google/uuid`, `golang.org/x/exp`, `golang.org/x/sync` and `golang.org/x/sys` outside the standard library
- **Predictable performance** - documented complexity per structure, zero-allocation hot paths where possible

## Contents

- [Features](#features)
- [How It Works](#how-it-works)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Performance](#performance)
- [Architecture](#architecture)
- [Testing](#testing)
- [Development](#development)
- [Contributing](#contributing)
- [Versioning](#versioning)
- [License](#license)

## Features

### Data Structures

#### Linear Data Structures
- **LinkedList** - Doubly-linked list with O(1) operations at both ends, plus O(1) `MoveToHead`/`MoveToTail` recency relinking
- **Stack** - LIFO data structure built on LinkedList
- **Queue** - FIFO data structure built on LinkedList
- **Node** - Foundation for building custom linked data structures

#### Tree Structures
- **BST (Binary Search Tree)** - Iterative BST with O(log n) average-case operations, supports multiple traversal orders
- **Heap** - Generic binary heap (min/max) with O(log n) insert/delete and O(1) peek
- **Fenwick Tree (Binary Indexed Tree)** - Efficient prefix sums and point updates in O(log n) time
- **Segment Tree** - Generic segment tree for range queries with configurable depth/breadth, DFS/BFS traversal, and level-based node organization
- **B-Tree** - Self-balancing tree with O(log n) operations, range queries, and floor/ceiling lookups
- **MTree (Multi-way Tree)** - Generic M-way tree with configurable breadth/depth, hierarchy building, and cycle detection

#### Graph Structures
- **DAG (Directed Acyclic Graph)** - Directed graph with cycle detection via Kahn's algorithm, group-based node organization

#### Grids
- **Grid** - Generic two-dimensional grid stored in one flat slice, with row, column and neighbor iteration, and transposed and sub-grid views that copy nothing
- **Grid paths** - Breadth-first search (also a flood fill) and cheapest paths between grid cells, with 4 or 8 directions

#### Caching
- **LRU (Least Recently Used)** - Generic, thread-safe LRU cache with O(1) `Put`/`Get`/`Delete`, `Clear`, and automatic eviction of the least recently used entry at capacity
- **Ring** - Generic, thread-safe cache of the newest entries of a sequence, with shared-lock reads, batch insert, and no allocation after creation

### Utilities

- **Serial** - High-performance, thread-safe ID generator with sharding and architecture-aware cache-line padding
- **NSum** - Fast hash function for combining uint64 pairs using the golden ratio

## How It Works

Animated illustrations of each package (sources in [`assets/`](assets)).

### `pkg/node` — linked nodes and iterators

Nodes carry an immutable ID plus `next`/`prev` pointers; `node.NextNodes` and
`node.PrevNodes` walk the chain in either direction as `iter.Seq2[int, *Node]`.

![pkg/node: forward and backward iteration](assets/node.svg)

### `pkg/list` — LinkedList, Stack and Queue

`LinkedList` is O(1) at both ends; `Stack` pushes and pops at the tail, `Queue`
enqueues at the rear and dequeues from the front.

![pkg/list: stack push/pop and queue enqueue/dequeue](assets/list.svg)

### `pkg/tree` — BST, heap, Fenwick, B-tree and segment

**BST** — `Insert` compares and descends until it finds an empty slot; `InOrder` then
yields the keys in sorted order.

![pkg/tree: BST insert and in-order traversal](assets/tree.svg)

**Heap** — a binary heap stored in a slice: `Push` appends and bubbles up,
`Pop` moves the last element to the root and bubbles it down.

![pkg/tree: min-heap push and pop](assets/heap.svg)

**Fenwick** — `t[i]` holds the sum of the `i & -i` elements ending at `i`;
`Query` strips the lowest set bit to collect a prefix sum, `Update` adds it to
reach every range that covers the index.

![pkg/tree: Fenwick prefix query and point update](assets/fenwick.svg)

**BTree** — nodes hold up to `2t-1` keys; `Insert` splits a full child before
descending into it, lifting the median, so every leaf stays at the same depth.

![pkg/tree: B-tree insert with a proactive split, then Range](assets/btree.svg)

**Segment** — a multi-way tree bounded by `maxBreadth × maxDepth`, with a node
map for O(1) lookup by ID and a `levelMap` index used by level-based selection.

![pkg/tree: segment insert, depth limit, RemovePromote and level visit](assets/segment.svg)

### `pkg/dag` — grouped DAG with Kahn's algorithm

`IsAcyclic` repeatedly dequeues nodes with in-degree 0 and drops their edges; if
every node drains, the graph has no cycle.

![pkg/dag: Kahn's algorithm draining a grouped graph](assets/dag.svg)

### `pkg/lru` — least-recently-used cache

`Put` unshifts new keys at the head, `Get` moves a hit to the head, and once at
capacity the tail (least recently used) entry is evicted.

![pkg/lru: put, get and eviction at capacity 3](assets/lru.svg)

### `pkg/ring` — newest entries of a sequence

The ID picks the slot (`id % capacity`), so each new entry replaces the one exactly
`capacity` older. A slot remembers its ID, and an older ID never replaces a newer one.

![pkg/ring: batch put, replacement, range read across the wrap, and an ignored older ID](assets/ring.svg)

### `pkg/serial` — sharded ID generator

`Next(key)` hashes the key to one of 64 cache-line-padded shards and atomically
increments that shard's counter, so the same key always gets the next value in
its own sequence.

![pkg/serial: keys hashed to padded atomic shards](assets/serial.svg)

### `pkg/grid` — two-dimensional grid in one slice

Rows are stored one after another, so a cell is found with one multiplication. Views
only change the steps between rows and columns: `Transposed` swaps them, and `SubGrid`
keeps them but starts at another cell.

![pkg/grid: cell lookup, neighbors, transposed view, and a fill through a sub-grid](assets/grid.svg)

`BFS` spreads from the start wave by wave, so it yields the nearest cells first.
`ShortestPath` always continues from the cell with the lowest total cost, so it takes a
longer way around when that is cheaper.

![pkg/grid: BFS distances around a wall, and the cheapest path avoiding an expensive cell](assets/grid-path.svg)

## Installation

```bash
go get github.com/barnowlsnest/go-datalib/v5
```

Requires the Go version declared in [go.mod](go.mod) (currently Go 1.27), since the
library relies on generics and the standard library `iter` package for range-over-func
iteration.

## Quick Start

### LinkedList

```go
import (
	"github.com/barnowlsnest/go-datalib/v5/pkg/list"
	"github.com/barnowlsnest/go-datalib/v5/pkg/node"
)

l := list.New()

first := node.New(1, nil, nil)
second := node.ID(2) // node.ID is shorthand for an unlinked node
l.Push(first)
l.Push(second)

// Inspect the ends without removing (returns a copy plus an ok flag)
head, okHead := l.Head()
tail, okTail := l.Tail()

// ID-only convenience API
l.PushID(3)
l.UnshiftID(0)
headID, errHead := l.HeadID()  // node.ErrNil when the list is empty
tailID, errTail := l.TailID()

// O(1) recency relinking; requires a node that is in the list, otherwise it is a no-op
l.MoveToHead(second)
l.MoveToTail(first)

n := l.Pop()            // Remove and return the tail node
front := l.Shift()      // Remove and return the head node
id, errPop := l.PopID() // Remove the tail and return only its ID
size := l.Size()
```

### Stack

```go
import (
	"github.com/barnowlsnest/go-datalib/v5/pkg/list"
	"github.com/barnowlsnest/go-datalib/v5/pkg/node"
)

s := list.NewStack()
s.Push(node.New(1, nil, nil))
s.Push(node.New(2, nil, nil))

top, ok := s.Peek()  // View top without removing
n := s.Pop()         // Remove and return top
isEmpty := s.IsEmpty()
size := s.Size()
```

### Queue

```go
import (
	"github.com/barnowlsnest/go-datalib/v5/pkg/list"
	"github.com/barnowlsnest/go-datalib/v5/pkg/node"
)

q := list.NewQueue()
q.Enqueue(node.New(1, nil, nil))
q.Enqueue(node.New(2, nil, nil))

front, okFront := q.PeekFront()  // View front without removing
rear, okRear := q.PeekRear()     // View rear without removing
n := q.Dequeue()                 // Remove from front
isEmpty := q.IsEmpty()
size := q.Size()
```

### Serial ID Generator

```go
import "github.com/barnowlsnest/go-datalib/v5/pkg/serial"

// Use the package-level singleton...
gen := serial.Seq()

// ...or create an independent generator with its own counters
own := &serial.Serial{}
_ = own

// Generate sequential IDs per key
id1 := gen.Next("user")     // Returns 1
id2 := gen.Next("user")     // Returns 2
id3 := gen.Next("product")  // Returns 1 (different key)

// Read current value
current := gen.Current("user")  // Returns 2
```

### NSum Hash Function

```go
import "github.com/barnowlsnest/go-datalib/v5/pkg/serial"

// Hash two uint64 values into a single hash
nodeA := uint64(123)
nodeB := uint64(456)
edgeHash := serial.NSum(nodeA, nodeB)

// Order is normalized: NSum(a, b) == NSum(b, a)
// Useful for creating undirected edge identifiers
```

### Binary Search Tree (BST)

```go
import (
	"fmt"
	"github.com/barnowlsnest/go-datalib/v5/pkg/tree"
	"github.com/barnowlsnest/go-datalib/v5/pkg/node"
)

// Create a new BST
bst := tree.NewBST[int]()

// Insert values (node, value)
bst.Insert(node.New(1, nil, nil), 50)
bst.Insert(node.New(2, nil, nil), 30)
bst.Insert(node.New(3, nil, nil), 70)
bst.Insert(node.New(4, nil, nil), 20)
bst.Insert(node.New(5, nil, nil), 40)

// Search for a value
found := bst.Search(30)  // Returns *BinaryNode[int] or nil

// Delete a value
deleted := bst.Delete(30)  // Returns true if deleted

// Traverse the tree (in-order, pre-order, post-order, level-order)
bst.InOrder(func(n *tree.BinaryNode[int]) {
	fmt.Println(n.Value())  // Prints: 20, 30, 40, 50, 70
})

// Get min/max values
min := bst.Min()  // Returns node with value 20
max := bst.Max()  // Returns node with value 70

// Check tree properties
size := bst.Size()      // Number of nodes
height := bst.Height()  // Tree height
```

### Heap (Min/Max Binary Heap)

```go
import "github.com/barnowlsnest/go-datalib/v5/pkg/tree"

// Create a min-heap (smallest element on top)
minHeap := tree.NewMin[int]()
minHeap.Push(50)
minHeap.Push(30)
minHeap.Push(70)
minHeap.Push(20)

top, _ := minHeap.Peek()  // Returns 20 (smallest)
min, _ := minHeap.Pop()   // Removes and returns 20

// Create a max-heap (largest element on top)
maxHeap := tree.NewMax[int]()
maxHeap.Push(50)
maxHeap.Push(30)
maxHeap.Push(70)

max, _ := maxHeap.Pop()  // Removes and returns 70 (largest)

// Build heap from existing slice (O(n) heapify)
data := []int{3, 2, 1, 5, 4}
heap := tree.HeapFromSlice(data, func(a, b int) bool { return a < b })

// Custom comparator, optionally with a preallocated backing slice
byLength := func(a, b string) bool { return len(a) < len(b) }
shortest := tree.NewHeap[string](byLength)
buffered := tree.NewWithCapacity[string](byLength, 64)

// Inspect and reset
snapshot := heap.ToSlice() // Copy of the backing slice (heap order)
heap.Clear()

// Remove any element, not only the top one: an indexed heap keeps
// each element's index up to date (-1 once it is removed)
type task struct {
    due   int
    index int
}
tasks := tree.NewIndexedHeap(
    func(a, b *task) bool { return a.due < b.due },
    func(t *task, i int) { t.index = i },
)
t := &task{due: 5}
tasks.Push(t)
tasks.Remove(t.index) // O(log n)
```

### Fenwick Tree (Binary Indexed Tree)

```go
import "github.com/barnowlsnest/go-datalib/v5/pkg/tree"

// Create from slice
data := []int{3, 2, -1, 6, 5, 4, -3, 3, 7, 2, 3}
ft := tree.FromSlice(data)

// Query prefix sum (1-indexed)
sum := ft.Query(5)  // Sum of elements from index 1 to 5

// Update element (add delta)
ft.Update(3, 5)   // Add 5 to element at index 3
ft.Update(3, -2)  // Subtract 2 from element at index 3

// Range sum query
rangeSum := ft.RangeQuery(2, 7)  // Sum from index 2 to 7

// Absolute set/get of a single element (1-indexed)
ft.Set(3, 10)      // Overwrite element at index 3 with 10
value := ft.Get(3) // Returns 10

// Inspect and reset
values := ft.ToSlice() // Copy of the underlying values
ft.Clear()             // Reset all elements to zero

// Create empty tree
ft2 := tree.NewFenwick[int](100)  // Size 100
size := ft2.Size()
```

### Segment Tree

```go
import (
	"fmt"
	"github.com/barnowlsnest/go-datalib/v5/pkg/tree"
)

// Create a new segment tree with alias, ID, max breadth, and max depth
seg := tree.NewSegment[string]("users", 1, 10, 5)

// Create and insert root node
root, err := tree.NewNode[string](1, 10, tree.ValueOpt("root"))
if err != nil {
	panic(err)
}
seg.Insert(root, 0)  // Insert root with parentID 0 (no parent)

// Insert child nodes
child1, err := tree.NewNode[string](2, 10, tree.ValueOpt("child1"))
if err != nil {
	panic(err)
}
seg.Insert(child1, root.ID())

child2, err := tree.NewNode[string](3, 10, tree.ValueOpt("child2"))
if err != nil {
	panic(err)
}
seg.Insert(child2, root.ID())

// Query segment properties
height := seg.Height()              // Current tree height
length := seg.Length()              // Number of nodes
capacity := seg.Capacity()          // Max total nodes
remaining := seg.RemainingCapacity()

// Get nodes
rootNode, _ := seg.Root()
nodeByID, _ := seg.NodeByID(2)

// Traversal
seg.DFS(func(n *tree.Node[string]) bool {
	fmt.Println(n.Val())
	return true  // continue traversal
})

seg.BFS(func(n *tree.Node[string]) bool {
	fmt.Println(n.Val())
	return true
})

// Level-based operations
seg.ForEachNodeAtLevel(1, func(n *tree.Node[string]) bool {
	return true
})

// Selection
nodes := seg.Select(func(n *tree.Node[string]) bool {
	return n.Val() == "child1"
})

one, _ := seg.SelectOne(func(n *tree.Node[string]) bool {
	return n.Val() == "child2"
})

atLevel, _ := seg.SelectAtLevel(1, func(n *tree.Node[string]) bool {
	return true
})

// Node management
seg.Link(root.ID(), child1.ID())        // Link existing nodes
seg.Unlink(root.ID(), child1.ID())      // Break relationship
seg.RemoveCascade(child1.ID())          // Remove node and descendants
seg.RemovePromote(child1.ID())          // Remove and promote children
```

### B-Tree

```go
import (
	"fmt"
	"github.com/barnowlsnest/go-datalib/v5/pkg/tree"
)

// Create a B-tree with minimum degree 3
bt := tree.NewBTree[uint64, string](3)

// Insert key-value pairs
bt.Insert(100, "first")
bt.Insert(200, "second")
bt.Insert(50, "third")
bt.Insert(150, "fourth")

// Search for a value
value, found := bt.Search(100)  // Returns "first", true

// Check if key exists
exists := bt.Contains(100)  // true

// Delete a key
deleted := bt.Delete(100)  // true

// Get min/max entries
minKey, minVal, _ := bt.Min()  // 50, "third"
maxKey, maxVal, _ := bt.Max()  // 200, "second"

// Floor/Ceiling queries
floorKey, floorVal, _ := bt.Floor(125)    // Largest key <= 125: 50, "third"
ceilKey, ceilVal, _ := bt.Ceiling(125)    // Smallest key >= 125: 150, "fourth"

// Range iteration
for entry := range bt.Range(50, 200) {
	fmt.Printf("%d: %s\n", entry.Key, entry.Value)
}

// Iterate all entries in sorted order
for entry := range bt.All() {
	fmt.Printf("%d: %s\n", entry.Key, entry.Value)
}

// Get all keys/values
keys := bt.Keys()      // []uint64
values := bt.Values()  // []string

// Tree properties
size := bt.Size()
height := bt.Height()
isEmpty := bt.IsEmpty()
bt.Clear()
```

### Directed Acyclic Graph (DAG)

```go
import "github.com/barnowlsnest/go-datalib/v5/pkg/dag"

// Create a new DAG
g := dag.New()

// Create groups first
g.AddGroup("build")
g.AddGroup("test")

// Define nodes with group membership
task1 := dag.GroupNode{ID: 1, Group: "build"}
task2 := dag.GroupNode{ID: 2, Group: "build"}
task3 := dag.GroupNode{ID: 3, Group: "test"}

// Add nodes to their groups
g.AddNode(task1)
g.AddNode(task2)
g.AddNode(task3)

// Add edges (dependencies) - edge IDs are auto-generated using NSum
g.AddEdge(task1, task2)  // task1 -> task2
g.AddEdge(task2, task3)  // task2 -> task3

// Check if graph is acyclic. IsAcyclic runs Kahn's algorithm in a goroutine
// and returns a <-chan bool that yields a single result.
isAcyclic := <-g.IsAcyclic()  // true if the graph has no cycles

// Query relationships
hasEdge := g.HasEdge(task1, task2)           // true
predecessors, _ := g.GetBackRefsOf(task3)    // Returns [task2]

// Iterate over neighbors
g.ForEachNeighbour(task1, func(edge dag.AdjacencyEdge, err error) {
	// edge.From, edge.To, edge.Edge (ID)
})

// Get all nodes in a group
buildNodes, _ := g.GetNodes("build")  // Returns [task1, task2]

// List all groups
groups := g.ListGroups()  // Returns ["build", "test"]
```

### Multi-way Tree (MTree)

```go
import (
	"context"
	"github.com/barnowlsnest/go-datalib/v5/pkg/tree"
	"github.com/barnowlsnest/go-datalib/v5/pkg/serial"
)

// Create nodes with maximum breadth (max children)
root, _ := tree.NewNode[string](1, 5, tree.ValueOpt("CEO"))

// Attach children using ParentOpt during creation
engineering, _ := tree.NewNode[string](2, 3,
	tree.ValueOpt("Engineering"),
	tree.ParentOpt(root),
)

sales, _ := tree.NewNode[string](3, 3,
	tree.ValueOpt("Sales"),
	tree.ParentOpt(root),
)

// Or attach children manually
backend, _ := tree.NewNode[string](4, 0, tree.ValueOpt("Backend"))
engineering.AttachChild(backend)

// Query operations
children, _ := root.SelectChildrenFunc(func(n *tree.Node[string]) bool {
	return n.Val() == "Engineering"
})

// Select single child by predicate
eng, _ := root.SelectOneChildFunc(func(n *tree.Node[string]) bool {
	return n.Val() == "Engineering"
})

// Concurrent child selection by multiple values
ctx := context.Background()
selected, _ := root.SelectOneChildByEachValue(ctx, "Engineering", "Sales")

// Build from model with cycle detection
model := tree.HierarchyModel{
	tree.RootTag: {"Company"},
	"Company":     {"Engineering", "Sales"},
	"Engineering": {"Frontend", "Backend"},
}
idGen := func() uint64 { return serial.Seq().Next("company") }
rootNode, err := tree.Hierarchy(model, 10, idGen)
if err != nil {
	// Handles cycles: A→B→A will return error
	panic(err)
}

// Convert back to model
modelCopy, _ := tree.ToModel(rootNode)

// Node operations
backend.Detach()                    // Detach from parent
backend.Move(sales)                 // Move to new parent
engineering.MoveChildren(sales)     // Move all children to new parent
root.DetachChild(sales)             // Detach specific child
root.DetachChildFunc(func(n *tree.Node[string]) bool {
	return n.Val() == "Sales"       // Detach children matching predicate
})
```

### LRU Cache

```go
import (
	"errors"
	"github.com/barnowlsnest/go-datalib/v5/pkg/lru"
)

// Create a thread-safe LRU cache with a capacity.
// A non-positive capacity falls back to the default (1024).
cache := lru.New[string](2)

// Insert or update values (keys are uint64, values are pointers)
v1, v2 := "first", "second"
cache.Put(1, &v1)
cache.Put(2, &v2)

// Get marks the entry as most recently used
value, err := cache.Get(1)  // Returns &v1, nil
if errors.Is(err, lru.ErrCacheMiss) {
	// key not cached
}

// Inserting beyond capacity evicts the least recently used entry.
// Key 1 was just accessed, so key 2 is evicted here.
v3 := "third"
cache.Put(3, &v3)

_, err = cache.Get(2)        // Returns nil, lru.ErrCacheMiss
size := cache.Len()          // Number of cached entries: 2

// Remove specific keys (missing keys are ignored) or drop everything.
// Both free capacity for reuse; the configured capacity is preserved.
cache.Delete(1, 3)
cache.Clear()
```

### Ring Cache

Use it instead of the LRU when IDs are sequential and readers want the newest entries,
such as the tail of a log. Keep the LRU for sparse or random keys, or when popular
entries should stay whatever their age.

```go
import (
	"errors"
	"github.com/barnowlsnest/go-datalib/v5/pkg/ring"
)

// Create a thread-safe ring that holds the newest 4 entries of a sequence.
// A non-positive capacity falls back to the default (1024).
cache := ring.New[string](4)

// Store one entry, or a batch of consecutive IDs under one lock
a, b, c, d, e := "a", "b", "c", "d", "e"
cache.Put(1, &a)
cache.PutRange(2, []*string{&b, &c, &d, &e})  // IDs 2 to 5; 5 replaces 1

// An older ID never replaces a newer one, so late loads are harmless
cache.Put(1, &a)  // Ignored: the slot holds 5

value, err := cache.Get(5)  // Returns &e, nil
if errors.Is(err, ring.ErrCacheMiss) {
	// ID not cached
}

// Read consecutive IDs into a reusable slice. A gap returns the values before
// it with ring.ErrCacheMiss, so the first missing ID is from + number of values.
page := make([]*string, 0, 4)
page, err = cache.GetRange(3, 5, page[:0])  // Returns [&c, &d, &e], nil
page, err = cache.GetRange(4, 6, page[:0])  // Returns [&d, &e], ring.ErrCacheMiss

// Remove a range of IDs or drop everything. The capacity is preserved.
cache.DeleteRange(0, 3)
size := cache.Len()  // Number of cached entries: 2
cache.Clear()
```

### Grid

```go
import (
	"errors"
	"fmt"
	"github.com/barnowlsnest/go-datalib/v5/pkg/grid"
)

g, err := grid.WithRows([][]int{
	{1, 2, 3},
	{4, 5, 6},
	{7, 8, 9},
})
// Also: grid.NewFlattened[int](3, 3) for a zero-filled grid, and
// grid.WithSlice(3, 3, values) for values listed row by row

// Read and write cells by row and column
value, err := g.GetCell(1, 2)  // Returns 6, nil
err = g.SetCell(0, 0, 10)
_, err = g.GetCell(3, 0)
if errors.Is(err, grid.ErrOutOfRowsRange) {
	// No such row; g.InBounds(3, 0) checks without an error
}

// Visit every cell, one row or column, or the cells around a position
for pos, v := range g.All() {
	fmt.Println(pos.Row, pos.Col, v)
}
for col, v := range g.Row(1, true) {  // false goes right to left
	fmt.Println(col, v)  // 4, 5, 6
}
for pos, v := range g.Neighbors4(0, 0) {  // Neighbors8 adds the diagonals
	fmt.Println(pos.Row, pos.Col, v)  // 2, then 4
}

// Views copy nothing and share cells with the original
block, err := g.SubGrid(1, 1, 2, 2)  // Rows {5, 6} and {8, 9}
block.Fill(0)                        // Also clears those cells in g
flipped := g.Transposed()            // Rows become columns

// Independent copies
clone := g.Clone()
rows := flipped.ToRows()  // [][]int{{10, 4, 7}, {2, 0, 0}, {3, 0, 0}}
```

### Grid Paths

```go
import (
	"errors"
	"fmt"
	"github.com/barnowlsnest/go-datalib/v5/pkg/grid"
)

// Each cell holds the cost of entering it; 0 is a wall
g, err := grid.WithRows([][]int{
	{1, 9, 1},
	{1, 0, 1},
	{1, 1, 1},
})
start, end := grid.Pos{Row: 0, Col: 0}, grid.Pos{Row: 0, Col: 2}

// Visit reachable cells, nearest first. grid.WithDiagonals adds diagonal moves.
isOpen := func(_ grid.Pos, v int) bool { return v != 0 }
for pos, distance := range g.BFS(start, grid.Orthogonal, isOpen) {
	fmt.Println(pos.Row, pos.Col, distance)
}

// Find the cheapest path. The cost may depend on both cells; false forbids the move.
cells, total, err := g.ShortestPath(start, end, grid.Orthogonal,
	func(_, _ grid.Pos, v int) (int, bool) { return v, v != 0 })
// total is 6: down, around the wall and up again, as the direct way costs 10
if errors.Is(err, grid.ErrNoPath) {
	// end cannot be reached
}
```

## Performance

### Ring vs LRU Benchmarks (darwin/arm64, 10 CPUs, Go 1.27)

Sequential IDs at capacity 4096, medians of 10 runs. Range operations cover 64 entries.

| Operation                             | LRU                | Ring              | Speedup |
|---------------------------------------|--------------------|-------------------|---------|
| `Put`                                 | 117 ns, 3 allocs   | 16 ns, 0 allocs   | 7.3x    |
| Put 64 entries ¹                      | 7553 ns, 192 allocs | 106 ns, 0 allocs | 71x     |
| `Get`                                 | 15.9 ns            | 12.6 ns           | 1.3x    |
| `GetRange`                            | 779 ns             | 91 ns             | 8.5x    |
| `GetRange`, all CPUs                  | 905 ns             | 154 ns            | 5.9x    |
| `GetRange`, all CPUs plus a writer    | 852 ns             | 148 ns            | 5.8x    |
| `DeleteRange` and putting them back   | 5442 ns            | 1094 ns           | 5.0x    |
| Memory per entry, without the value   | 76 B               | 16 B              | 4.8x less |

¹ One `PutRange` on the ring; 64 `Put` calls on the LRU, which has no batch insert.

These numbers are for the ring's intended use. The ring allocates all its slots up front,
while the LRU grows as entries arrive. Reproduce them with:

```bash
go test -run '^$' -bench . -benchmem -count 10 ./pkg/ring | tee bench.txt
benchstat -col /impl bench.txt
```

### Serial Benchmarks (Apple M1 Max)

- **Next() same key**: 6.9 ns/op (0 allocs)
- **Next() parallel same key**: 74.5 ns/op
- **Next() parallel different keys**: 22.8 ns/op
- **Current() parallel**: 0.9 ns/op
- **NSum()**: ~1-2 ns/op

The sharded design with cache-line alignment significantly reduces contention in high-concurrency scenarios.

## Architecture

### Memory Safety

All data structures return copies of nodes during Pop/Shift/Dequeue operations with cleared references to prevent memory leaks.

### Thread Safety

- **Serial package**: Fully thread-safe using atomic operations
- **LRU cache**: Fully thread-safe using an internal mutex
- **Ring cache**: Fully thread-safe using an internal read-write mutex; reads share the lock
- **Linear data structures** (LinkedList, Stack, Queue): Require external synchronization for concurrent access
- **Tree structures** (BST, Heap, Fenwick, MTree): Require external synchronization for concurrent access
- **Graph structures** (DAG): Require external synchronization for concurrent access
- **Grid**: Requires external synchronization for concurrent access; views share cells, so they need the same lock as the original
- **MTree.SelectOneChildByEachValue**: Context-aware concurrent child selection with proper goroutine synchronization

### Complexity Summary

| Data Structure | Insert                   | Delete                   | Search/Query             | Space  |
|----------------|--------------------------|--------------------------|--------------------------|--------|
| LinkedList     | O(1)                     | O(1)                     | O(n)                     | O(n)   |
| Stack          | O(1)                     | O(1)                     | O(1) peek                | O(n)   |
| Queue          | O(1)                     | O(1)                     | O(1) peek                | O(n)   |
| BST            | O(log n) avg, O(n) worst | O(log n) avg, O(n) worst | O(log n) avg, O(n) worst | O(n)   |
| Heap           | O(log n)                 | O(log n)                 | O(1) peek                | O(n)   |
| Fenwick Tree   | O(log n)                 | N/A                      | O(log n)                 | O(n)   |
| Segment Tree   | O(1)                     | O(1)                     | O(n) traversal           | O(n)   |
| B-Tree         | O(log n)                 | O(log n)                 | O(log n)                 | O(n)   |
| MTree          | O(1) attach              | O(1) detach              | O(n) traversal           | O(n)   |
| DAG            | O(1)                     | O(1)                     | O(V+E) cycle detection   | O(V+E) |
| LRU Cache      | O(1)                     | O(1) delete/evict        | O(1)                     | O(n)   |
| Ring Cache     | O(1)                     | O(min(range, capacity))  | O(1)                     | O(capacity) |
| Grid           | O(1) set                 | N/A                      | O(1) get                 | O(rows × columns) |

On a grid of n cells, `BFS` takes O(n) time and `ShortestPath` O(n log n); both use O(n) memory.

### Performance Optimizations

- **Cache-line alignment**: Serial package uses 64-byte alignment to prevent false sharing
- **Sharding**: 64 shards distribute atomic operations for reduced contention
- **Zero allocations**: All operations avoid heap allocations where possible

## Testing

This project uses [Task](https://taskfile.dev) for build automation. All test, build, and benchmark commands should be run via Task:

```bash
# Run all tests with coverage
task go-test

# Check coverage with threshold validation
task go-coverage

# Run all benchmarks
task go-bench

# Run serial package benchmarks only
task go-bench-serial
```

## Development

### Available Tasks

```bash
# Code Quality
task go-fmt        # Format code
task go-vet        # Run go vet
task go-lint       # Run linter with auto-fix
task sanity        # Run all checks: format, vet, lint, test, coverage

# Build
task go-build      # Build all packages
task build         # Full build pipeline (sanity + build)

# Testing & Benchmarks
task go-test       # Run tests with coverage
task go-coverage   # Check coverage meets 80% threshold
task go-bench      # Run all benchmarks with memory stats
task go-bench-serial  # Run serial package benchmarks

# Maintenance
task go-update     # Update dependencies (go mod tidy)
```

### Continuous Integration

GitHub Actions runs on every push and pull request to `main`:

- `.github/workflows/build.yml` - `task go-build` and `task go-test`
- `.github/workflows/golangci-lint.yml` - `golangci-lint` using [.golangci.yml](.golangci.yml)

Both jobs resolve the toolchain from `go-version-file: go.mod`, so bumping the Go
version in `go.mod` is all that is needed to move CI.

### Quick Commands

```bash
# Most common workflow
task sanity        # Format, vet, lint, test, coverage check
task build         # Full build pipeline
```

## Contributing

Contributions are welcome - bug reports, feature requests and pull requests alike.

1. Open an issue first for anything larger than a bug fix, so the design can be agreed
   before code is written.
2. Fork the repository and create a topic branch off `main`.
3. Add or update tests for your change. New code is expected to keep total coverage
   above the enforced 80% threshold.
4. Run the full check suite before pushing:

   ```bash
   task sanity
   ```

   This formats, vets, lints, tests and verifies coverage - the same checks CI runs.
5. Keep commits focused and use [Conventional Commits](https://www.conventionalcommits.org)
   style subjects (`feat:`, `fix:`, `docs:`, `chore:`), matching the existing history.
6. Open a pull request against `main` and describe the motivation along with the change.

Style expectations for this codebase:

- All struct fields stay private; expose behaviour through methods.
- Every exported identifier carries a doc comment.
- Data structures document their thread-safety guarantees explicitly.
- Prefer the standard library over new dependencies.

### Reporting Issues

Please include the library version, your Go version, and a minimal reproducible example.
For suspected security issues, contact the maintainers privately rather than opening a
public issue.

## Versioning

This module follows [Semantic Versioning](https://semver.org) and uses Go module major
version suffixes. The current major version is `v5`, so the import path is:

```go
import "github.com/barnowlsnest/go-datalib/v5/pkg/..."
```

Breaking changes ship only in a new major version with a new import path. The minimum
supported Go version is the one declared in [go.mod](go.mod) and may be raised in a
minor release.

## License

Released under the MIT License. See [LICENSE](LICENSE) for the full text.
