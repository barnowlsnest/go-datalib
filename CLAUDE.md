# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go data structures library (`go-datalib` v5) providing fundamental data structures including linked lists, stacks, queues, trees (BST, B-tree, heap, Fenwick, segment, multi-way), directed acyclic graphs, LRU and ring caches, a two-dimensional grid, and a thread-safe serial ID generator. The module uses modern Go features including generics and range-over-func iterators.

**Module:** `github.com/barnowlsnest/go-datalib/v5` (see `go.mod` for the required Go version)

## Commands

### Testing
- Run all tests: `go test -v ./...`
- Test specific package: `go test -v ./pkg/node`, `go test -v ./pkg/list`, `go test -v ./pkg/tree`, etc.
- Run tests with coverage: `go test -cover ./...`
- Run benchmarks: `go test -bench=. -benchmem ./...`
- Run serial benchmarks: `go test -bench=. -benchmem ./pkg/serial`
- Compare ring with LRU: `go test -run '^$' -bench=. -benchmem -count=10 ./pkg/ring > bench.txt && benchstat -col /impl bench.txt`

### Building
- Build the module: `go build ./...`
- Check module dependencies: `go mod tidy`

### Development
- Format code: `go fmt ./...`
- Vet code: `go vet ./...`
- Lint code: `golangci-lint run --fix`
- Clean module cache: `go clean -modcache`

## Architecture

### Core Components

The library is structured with a layered architecture across eight packages:

1. **Node Package** (`pkg/node/`): Provides the fundamental `Node` type for doubly-linked list structures
   - Constructors: `New(id, next, prev)` and `ID(id)` (shorthand for an unlinked node)
   - Immutable ID field (uint64) with getter access
   - Mutable next/prev pointers via `WithNext()` and `WithPrev()` methods
   - Iterator support: `Forward()`/`Backward()` returning `ForwardIterator`/`BackwardIterator`, plus the `Iterable` interface
   - Range-over-func support via `NextNodes()` and `PrevNodes()` returning `iter.Seq2[int, *Node]`
   - Custom errors: `ErrEOI` (end of iteration), `ErrNil`

2. **List Package** (`pkg/list/`): Implements `LinkedList`, `Stack`, and `Queue`
   - **LinkedList**: O(1) operations at both ends — `Push()`, `Pop()`, `Unshift()`, `Shift()`
     - Ends inspection: `Head()`, `Tail()` (return copies plus an ok flag)
     - ID convenience methods: `PushID()`, `PopID()`, `UnshiftID()`, `ShiftID()`, `HeadID()`, `TailID()`
     - Recency helpers: `MoveToHead()`, `MoveToTail()` (O(1) relink, used by `pkg/lru`)
     - Iteration: `IterNext()`, `IterPrev()` returning `iter.Seq2[int, *node.Node]`
     - Automatic size tracking; memory-safe node copying during removal
   - **Stack**: LIFO wrapper around LinkedList — `Push()`, `Pop()`, `Peek()`, `Size()`, `IsEmpty()`
   - **Queue**: FIFO wrapper around LinkedList — `Enqueue()`, `Dequeue()`, `PeekFront()`, `PeekRear()`, `Size()`, `IsEmpty()`

3. **Tree Package** (`pkg/tree/`): Multiple tree data structures using generics
   - **Node[T comparable]**: Generic multi-way tree node with children management
     - Attach/detach: `AttachChild()`, `AttachMany()`, `DetachChild()`, `DetachChildFunc()`, `Detach()`
     - Restructuring: `Move()`, `MoveChildren()`, `Swap()`
     - Selection: `SelectChildrenFunc()`, `SelectOneChildFunc()`, `SelectChildByID()`, `SelectOneChildByEachValue()` (concurrent with context, via `errgroup`)
     - Iteration: `ChildrenIter()` returning `iter.Seq2[uint64, *Node[T]]`
     - Introspection: `Level()`, `Breadth()`, `MaxBreadth()`, `Capacity()`, `IsRoot()`, `IsAttached()`, `IsDetached()`
     - Options pattern: `ValueOpt()`, `LevelOpt()`, `ParentOpt()`, `ChildOpt()`
   - **BinaryNode[T cmp.Ordered]**: Binary tree node embedding `*node.Node`, with `WithValue()`/`WithLeft()`/`WithRight()`/`WithLevel()` options and setters, plus role helpers (`AsRoot()`, `AsLeft()`, `AsRight()`, `IsRoot()`, …)
   - **BST[T cmp.Ordered]**: Binary Search Tree with `Insert()`, `Delete()`, `Search()`, `Min()`, `Max()`, `Height()`, `Size()`, `Root()` and traversals (`InOrder`, `PreOrder`, `PostOrder`, `LevelOrder`)
   - **Heap[T any]**: Generic binary heap — `NewHeap()` (custom comparator), `NewMin()`, `NewMax()`, `NewWithCapacity()`, `HeapFromSlice()` (O(n) heapify), `NewIndexedHeap()` (elements are told their index), `Push()`, `Pop()`, `Remove()` (by index), `Peek()`, `Clear()`, `ToSlice()`
   - **BTree[K cmp.Ordered, V any]**: B-tree with configurable min degree — `Insert()`, `Search()`, `Contains()`, `Delete()`, `Min()`, `Max()`, `Floor()`, `Ceiling()`, `Keys()`, `Values()`, `Clear()`, and iteration via `Range()`/`All()` returning `iter.Seq[BTreeEntry[K, V]]`
   - **Fenwick[T]**: Binary Indexed Tree for prefix sums — `NewFenwick()`, `FromSlice()`, `Update()`, `Set()`, `Get()`, `Query()`, `RangeQuery()`, `Clear()`, `ToSlice()`
   - **Segment[T comparable]**: Tree segment with capacity/depth constraints, aliases, level mapping — `Insert()`, `Link()`, `Unlink()`, `RemoveCascade()`, `RemovePromote()`, `NodeByID()`, `DFS()`, `BFS()`, `ForEachNodeAtLevel()`, `Select()`, `SelectAtLevel()`, `SelectOne()`
   - **Hierarchy**: Build trees from hierarchy models with cycle detection (uses `RootTag = "#root"`); `Hierarchy()` and `ToModel()`

4. **DAG Package** (`pkg/dag/`): Directed Acyclic Graph with group support
   - `Graph` type with group-based node organization: `AddGroup()`, `AddNode()`, `RemoveNode()`, `AddEdge()`, `RemoveEdge()`, `HasNode()`, `HasEdge()`, `GetNodes()`, `ListGroups()`, `GetBackRefsOf()`, `ForEachNeighbour()`
   - Cycle detection via `IsAcyclic()`, which runs Kahn's algorithm and returns `<-chan bool`
   - Types: `GroupNode`, `AdjacencyEdge`, `BackRefEdge`
   - Type aliases: `NodeID`/`EdgeID` (uint64), `GroupName`/`Name` (string), `ID` (`uuid.UUID`, used for the graph's own identity)

5. **LRU Package** (`pkg/lru/`): Generic, thread-safe Least-Recently-Used cache
   - `LRU[T any]` keyed by `uint64` with `*T` values, backed by `pkg/list.LinkedList` (recency order) plus a map for O(1) lookup
   - `New(capacity int)` falls back to `defaultLRUCapacity` (1024) for non-positive capacity
   - `Put()`, `Get()` (returns `ErrCacheMiss` on miss), `GetRange()` (consecutive keys under one lock, stops at the first miss), `Delete(keys ...uint64)`, `DeleteRange()` (work bounded by the cache size), `Clear()`, `Len()`, and eviction of the least-recently-used entry at capacity
   - Synchronized via an internal `sync.Mutex`

6. **Ring Package** (`pkg/ring/`): Generic, thread-safe cache of the newest entries of a sequence
   - `Ring[T any]` keyed by sequential `uint64` IDs with `*T` values, backed by one slice: slot = `id % capacity`. Use `pkg/lru` for sparse or random keys
   - `New(capacity int)` falls back to `defaultCapacity` (1024) for non-positive capacity and allocates every slot; later operations allocate nothing
   - `Put()`, `PutRange()` (consecutive IDs under one lock), `Get()` (returns `ErrCacheMiss` on miss), `GetRange()` (appends to `dst`, stops at the first miss), `DeleteRange()`, `Clear()`, `Len()`
   - Invariants: an older ID never replaces a newer one in its slot; a slot is empty when its value is nil, so nil values are ignored and ID 0 is valid; range loops must not wrap past the largest ID
   - Synchronized via an internal `sync.RWMutex`; reads change nothing and share the lock

7. **Serial Package** (`pkg/serial/`): Thread-safe sharded ID generator
   - `Serial` type with 64 shards padded with `cpu.CacheLinePad` (per-architecture cache line size) to prevent false sharing
   - `Next(key string) uint64` and `Current(key string) uint64`; `Seq()` returns a package-level singleton
   - FNV-1a hashing for key distribution
   - `NSum(from, to uint64) uint64` for order-independent hash combining (golden-ratio mixing)

8. **Grid Package** (`pkg/grid/`): Generic two-dimensional grid of fixed size
   - `Flattened[T any]` backed by one slice: cell offset = `row*rowStep + column*colStep`. `Pos{Row, Col}` names a cell
   - Constructors: `NewFlattened(rows, columns)` (zero-filled), `WithRows([][]T)`, `WithSlice(rows, columns, values)`; the last two copy their input
   - Cells and size: `GetCell()`, `SetCell()`, `InBounds()`, `Fill()`, `Rows()`, `Cols()`, `Len()`
   - Iteration: `All()`, `Neighbors4()`, `Neighbors8()` returning `iter.Seq2[Pos, T]`; `Row()`, `RowAsc()`, `RowDesc()`, `Column()`, `ColumnAsc()`, `ColumnDesc()` returning `iter.Seq2[int, T]`. Out-of-range arguments yield nothing
   - Views that share cells: `Transposed()`, `SubGrid()`. Independent copies: `Clone()`, `ToRows()`
   - Errors: `ErrOutOfRowsRange`, `ErrOutOfColumnsRange`, `ErrNegativeDimension`, `ErrTooLarge`, `ErrUnequalRows`, `ErrSizeMismatch`
   - Invariants: `rows*columns` always fits in an int; the `values` of a `SubGrid` may also hold cells outside the view, so use `Len()` rather than `len(values)` and go through `offset()`; a grid may have many rows but no cells, so loops over all rows must return early when `Len() == 0`
   - Path finding, methods that take `moves`, either `Orthogonal` or `WithDiagonals`:
     - `BFS(start, moves, passable)` returns `iter.Seq2[Pos, int]`: reachable cells with their distance, nearest first. The start always counts as passable; out of range yields nothing
     - `ShortestPath(from, to, moves, cost)` is a generic method (Go 1.27) over the cost type; it returns the cells, the total cost and an error. Dijkstra on `tree.NewIndexedHeap`; `cost(from, to, value)` returns any integer or float type, and false to forbid a move. A step must be removed from the heap before its total changes
     - Errors: `ErrNoPath`, `ErrInvalidCost` (negative or NaN), `ErrCostOverflow`, and the out-of-range errors above

### Key Dependencies

- `github.com/google/uuid` — UUID generation (DAG package)
- `github.com/stretchr/testify` — Testing framework
- `golang.org/x/exp` — Numeric constraints (`constraints` package, used by Fenwick and grid path costs)
- `golang.org/x/sync` — Errgroup for concurrent operations (tree node selection)
- `golang.org/x/sys` — `cpu.CacheLinePad` for architecture-aware shard padding (serial package)

Iterators come from the stdlib `iter` package, and sorting from stdlib `slices`; no shim packages are used.

### Design Patterns

- **Generics**: Extensive use throughout tree, heap, LRU, ring, and grid implementations
- **Options pattern**: Tree node and B-tree creation via functional options
- **Clean separation of concerns**: Node handles structure, higher-level types handle operations
- **Memory safety**: Node copies are returned during Pop/Shift to prevent memory leaks
- **Defensive programming**: Nil checks and safe empty collection handling throughout
- **Encapsulation**: Private fields with controlled public access via methods
- **Iterator compatibility**: Range-over-func via stdlib `iter.Seq`/`iter.Seq2`
- **Concurrency**: Sharded atomics in Serial; mutex in LRU; read-write mutex in Ring; context-aware concurrent selection in Tree

### Testing Strategy

The project uses comprehensive test suites with testify:
- **Node package**: Multiple test suites covering basic functionality, chaining, robustness, structural integrity, mutable operations, and iterators
- **List package**: Suites for LinkedList (basic, ID-based, combined, MoveToHead/MoveToTail) and functional tests for Stack and Queue including edge cases
- **Tree package**: Tests for BST, B-tree, heap, Fenwick tree, segment, hierarchy, and generic nodes
- **DAG package**: Graph construction, edge validation, memory consistency, cycle detection, concurrency, benchmarks, and error handling tests
- **LRU package**: Capacity defaulting, hit/miss behavior, eviction order, delete, clear, and recency preservation
- **Ring package**: Slot replacement, range reads and deletes, largest-ID edge cases, random operations checked against a simple model, concurrency (run with `-race`), and benchmarks against `pkg/lru`
- **Serial package**: Concurrency tests and benchmarks for sharded ID generation
- **Grid package**: Construction and overflow checks, cell bounds, iterators, neighbors, views sharing cells, independent copies, and path finding on random grids checked against a simple model. Path tests need costs that depend on the direction of a move, otherwise a cheaper way to a known cell never occurs
- **Coverage**: All packages maintain thorough test coverage; 80% minimum enforced

### Continuous Integration

GitHub Actions workflows in `.github/workflows/`:
- `build.yml` — runs `task go-build` and `task go-test` on pushes and PRs to `main`
- `golangci-lint.yml` — runs `golangci-lint` (config in `.golangci.yml`)

Both resolve the toolchain from `go-version-file: go.mod`, so bumping the Go version in `go.mod` is enough.

## Development Notes

- All struct fields are private; use provided getter/setter methods
- Node IDs are uint64 and immutable after creation
- LinkedList, Stack, Queue, and Grid are not thread-safe; external synchronization required for concurrent access
- Serial package is thread-safe by design (sharded atomics); LRU is thread-safe via an internal mutex; Ring via an internal read-write mutex
- Test files use testify/assert and testify/suite for organized test structure

## Sanity Checks

**CRITICAL**: You MUST ALWAYS run the sanity task after ANY code change before considering the task complete:

```bash
task sanity
```

This single command runs all necessary checks in the correct order:
1. Updates dependencies (`go mod tidy`)
2. Formats code (`go fmt ./...`)
3. Vets code (`go vet ./...`)
4. Runs linter (`golangci-lint run --fix`)
5. Runs all tests (`go test -cover ./...`)
6. Verifies code coverage meets 80% threshold

**NEVER use individual go commands for sanity checks - ALWAYS use `task sanity`.**

These checks ensure code quality, prevent regressions, and maintain project standards. Never skip sanity checks.
