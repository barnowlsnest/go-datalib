// Package grid provides a generic two-dimensional grid stored in one flat slice.
//
// Flattened[T any] is created empty with NewFlattened, or filled with a copy of
// existing data by WithRows and WithSlice. Its size is fixed. Cells are
// addressed by zero-based row and column; GetCell and SetCell return an error
// when either is out of range, while iterators yield nothing.
//
// Iterators work with range-over-func: All visits every cell, Row and Column
// one line in either direction, and Neighbors4 and Neighbors8 the cells around
// a position.
//
// Transposed and SubGrid return views. A view copies no cells, so writes through
// it are visible in the original and the other way round, and it keeps all the
// original's cells in memory. Clone and ToRows return independent copies.
//
// BFS visits every cell that can be reached from a start, nearest first, and also
// serves as a flood fill. ShortestPath finds the cheapest path between two cells.
// Orthogonal and WithDiagonals choose whether they may move diagonally.
//
// A grid is not safe for concurrent use when any goroutine writes to it. Views
// share cells, so they need the same lock as the original.
package grid
