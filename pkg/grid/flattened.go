package grid

import (
	"errors"
	"iter"
	"math"
	"slices"

	"golang.org/x/exp/constraints"

	"github.com/barnowlsnest/go-datalib/v5/pkg/tree"
)

var (
	ErrOutOfRowsRange    = errors.New("out of rows range")
	ErrOutOfColumnsRange = errors.New("out of columns range")
	ErrNegativeDimension = errors.New("negative dimension")
	ErrTooLarge          = errors.New("grid too large")
	ErrUnequalRows       = errors.New("rows have different lengths")
	ErrSizeMismatch      = errors.New("number of values does not match dimensions")
	ErrNoPath            = errors.New("no path")
	ErrInvalidCost       = errors.New("cost is negative or not a number")
	ErrCostOverflow      = errors.New("total cost overflows its type")
)

// Pos is the position of a cell in a grid.
type Pos struct {
	Row int
	Col int
}

// neighborSteps are the distances to the cells around a cell, row by row.
var (
	neighborSteps4 = []Pos{
		{Row: -1, Col: 0},
		{Row: 0, Col: -1}, {Row: 0, Col: 1},
		{Row: 1, Col: 0},
	}
	neighborSteps8 = []Pos{
		{Row: -1, Col: -1}, {Row: -1, Col: 0}, {Row: -1, Col: 1},
		{Row: 0, Col: -1}, {Row: 0, Col: 1},
		{Row: 1, Col: -1}, {Row: 1, Col: 0}, {Row: 1, Col: 1},
	}
)

// Moves selects the cells that can be reached from a cell in one move.
type Moves uint8

const (
	// Orthogonal allows moves up, left, right and down.
	Orthogonal Moves = iota
	// WithDiagonals allows orthogonal and diagonal moves.
	WithDiagonals
)

// Cost is the type of the cost of a move.
type Cost interface {
	constraints.Integer | constraints.Float
}

// Flattened is a rows x columns grid backed by a single slice. Grids returned by
// Transposed and SubGrid share that slice with the original.
type Flattened[T any] struct {
	nRows   int
	nCols   int
	rowStep int // distance in values between adjacent rows
	colStep int // distance in values between adjacent columns
	values  []T // from the first cell to the last; in a SubGrid, also cells between its rows
}

// step is a cell reached by ShortestPath, with the cheapest way to it so far.
type step[C Cost] struct {
	pos       Pos
	prev      *step[C]
	total     C
	heapIndex int
}

// NewFlattened returns a zero-filled grid. It returns ErrNegativeDimension if
// rows or columns is negative, and ErrTooLarge if the number of cells does not
// fit in an int.
func NewFlattened[T any](rows, columns int) (*Flattened[T], error) {
	if err := checkDimensions(rows, columns); err != nil {
		return nil, err
	}
	return newFlattened[T](rows, columns), nil
}

// WithRows returns a grid holding a copy of rows, or ErrUnequalRows if they
// differ in length. No rows at all give a 0 x 0 grid.
func WithRows[T any](rows [][]T) (*Flattened[T], error) {
	columns := 0
	if len(rows) > 0 {
		columns = len(rows[0])
	}
	for _, row := range rows {
		if len(row) != columns {
			return nil, ErrUnequalRows
		}
	}
	f, err := NewFlattened[T](len(rows), columns)
	if err != nil {
		return nil, err
	}
	for r, row := range rows {
		copy(f.values[f.offset(r, 0):], row)
	}
	return f, nil
}

// WithSlice returns a grid holding a copy of values, which lists the cells row
// by row. It returns ErrSizeMismatch if len(values) is not rows*columns, and the
// same errors as NewFlattened for invalid dimensions.
func WithSlice[T any](rows, columns int, values []T) (*Flattened[T], error) {
	if err := checkDimensions(rows, columns); err != nil {
		return nil, err
	}
	if len(values) != rows*columns {
		return nil, ErrSizeMismatch
	}
	f := newFlattened[T](rows, columns)
	copy(f.values, values)
	return f, nil
}

// Rows returns the number of rows.
func (f *Flattened[T]) Rows() int {
	return f.nRows
}

// Cols returns the number of columns.
func (f *Flattened[T]) Cols() int {
	return f.nCols
}

// Len returns the total number of cells.
func (f *Flattened[T]) Len() int {
	return f.nRows * f.nCols
}

// InBounds reports whether the grid has a cell at the given row and column.
func (f *Flattened[T]) InBounds(rowIndex, colIndex int) bool {
	_, err := f.index(rowIndex, colIndex)
	return err == nil
}

// GetCell returns the value at the given row and column.
func (f *Flattened[T]) GetCell(rowIndex, colIndex int) (T, error) {
	i, err := f.index(rowIndex, colIndex)
	if err != nil {
		var zero T
		return zero, err
	}
	return f.values[i], nil
}

// SetCell stores value at the given row and column.
func (f *Flattened[T]) SetCell(rowIndex, colIndex int, value T) error {
	i, err := f.index(rowIndex, colIndex)
	if err != nil {
		return err
	}
	f.values[i] = value
	return nil
}

// Fill stores value in every cell.
func (f *Flattened[T]) Fill(value T) {
	if len(f.values) == f.Len() {
		for i := range f.values {
			f.values[i] = value
		}
		return
	}
	// values also holds cells outside this view, which must not change.
	for r := range f.nRows {
		for c := range f.nCols {
			f.values[f.offset(r, c)] = value
		}
	}
}

// All yields the position and value of every cell, row by row.
func (f *Flattened[T]) All() iter.Seq2[Pos, T] {
	return func(yield func(Pos, T) bool) {
		if f.Len() == 0 {
			return // there may still be many rows, all without cells
		}
		for r := range f.nRows {
			for c := range f.nCols {
				if !yield(Pos{Row: r, Col: c}, f.values[f.offset(r, c)]) {
					return
				}
			}
		}
	}
}

// Neighbors4 yields the position and value of the cells above, left, right and
// below the given one, in that order, skipping those outside the grid. It yields
// nothing if the given cell is out of range.
func (f *Flattened[T]) Neighbors4(rowIndex, colIndex int) iter.Seq2[Pos, T] {
	return f.neighbors(rowIndex, colIndex, neighborSteps4)
}

// Neighbors8 yields the position and value of the cells around the given one,
// diagonals included, row by row, skipping those outside the grid. It yields
// nothing if the given cell is out of range.
func (f *Flattened[T]) Neighbors8(rowIndex, colIndex int) iter.Seq2[Pos, T] {
	return f.neighbors(rowIndex, colIndex, neighborSteps8)
}

// Row yields (colIndex, value) of one whole row, left to right if asc is true,
// right to left otherwise. It yields nothing if rowIndex is out of range.
func (f *Flattened[T]) Row(rowIndex int, asc bool) iter.Seq2[int, T] {
	if asc {
		return f.RowAsc(rowIndex, 0)
	}
	return f.RowDesc(rowIndex, f.nCols-1)
}

// RowAsc yields (colIndex, value) of one row, from fromCol right to the last
// column. A negative fromCol starts at column 0. It yields nothing if rowIndex
// is out of range.
func (f *Flattened[T]) RowAsc(rowIndex, fromCol int) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		if rowIndex < 0 || rowIndex >= f.nRows {
			return
		}
		for c := max(fromCol, 0); c < f.nCols; c++ {
			if !yield(c, f.values[f.offset(rowIndex, c)]) {
				return
			}
		}
	}
}

// RowDesc yields (colIndex, value) of one row, from fromCol left to column 0.
// A fromCol past the end starts at the last column. It yields nothing if
// rowIndex is out of range.
func (f *Flattened[T]) RowDesc(rowIndex, fromCol int) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		if rowIndex < 0 || rowIndex >= f.nRows {
			return
		}
		for c := min(fromCol, f.nCols-1); c >= 0; c-- {
			if !yield(c, f.values[f.offset(rowIndex, c)]) {
				return
			}
		}
	}
}

// Column yields (rowIndex, value) of one whole column, top to bottom if asc is
// true, bottom to top otherwise. It yields nothing if colIndex is out of range.
func (f *Flattened[T]) Column(colIndex int, asc bool) iter.Seq2[int, T] {
	if asc {
		return f.ColumnAsc(colIndex, 0)
	}
	return f.ColumnDesc(colIndex, f.nRows-1)
}

// ColumnAsc yields (rowIndex, value) of one column, from fromRow down to the
// last row. A negative fromRow starts at row 0. It yields nothing if colIndex
// is out of range.
func (f *Flattened[T]) ColumnAsc(colIndex, fromRow int) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		if colIndex < 0 || colIndex >= f.nCols {
			return
		}
		for r := max(fromRow, 0); r < f.nRows; r++ {
			if !yield(r, f.values[f.offset(r, colIndex)]) {
				return
			}
		}
	}
}

// ColumnDesc yields (rowIndex, value) of one column, from fromRow up to row 0.
// A fromRow past the end starts at the last row. It yields nothing if colIndex
// is out of range.
func (f *Flattened[T]) ColumnDesc(colIndex, fromRow int) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		if colIndex < 0 || colIndex >= f.nCols {
			return
		}
		for r := min(fromRow, f.nRows-1); r >= 0; r-- {
			if !yield(r, f.values[f.offset(r, colIndex)]) {
				return
			}
		}
	}
}

// Transposed returns a view of the grid with rows and columns swapped. It copies
// no cells: writes through either grid are visible in the other. Use Clone for
// an independent copy.
func (f *Flattened[T]) Transposed() *Flattened[T] {
	return &Flattened[T]{
		nRows:   f.nCols,
		nCols:   f.nRows,
		rowStep: f.colStep,
		colStep: f.rowStep,
		values:  f.values,
	}
}

// SubGrid returns a view of a rows x columns block whose first cell is at the
// given row and column. It copies no cells: writes through either grid are
// visible in the other. Use Clone for an independent copy.
//
// The block must lie inside the grid, otherwise SubGrid returns
// ErrOutOfRowsRange or ErrOutOfColumnsRange. It may be empty. A negative size
// gives ErrNegativeDimension.
func (f *Flattened[T]) SubGrid(rowIndex, colIndex, rows, columns int) (*Flattened[T], error) {
	if rows < 0 || columns < 0 {
		return nil, ErrNegativeDimension
	}
	// Subtracting, unlike rowIndex+rows, cannot overflow.
	if rowIndex < 0 || rowIndex > f.nRows-rows {
		return nil, ErrOutOfRowsRange
	}
	if colIndex < 0 || colIndex > f.nCols-columns {
		return nil, ErrOutOfColumnsRange
	}
	sub := &Flattened[T]{
		nRows:   rows,
		nCols:   columns,
		rowStep: f.rowStep,
		colStep: f.colStep,
	}
	if sub.Len() > 0 {
		start := f.offset(rowIndex, colIndex)
		end := f.offset(rowIndex+rows-1, colIndex+columns-1) + 1
		sub.values = f.values[start:end:end]
	}
	return sub, nil
}

// Clone returns an independent copy of the grid, stored row by row.
func (f *Flattened[T]) Clone() *Flattened[T] {
	out := newFlattened[T](f.nRows, f.nCols)
	if f.Len() == 0 {
		return out // there may still be many rows, all without cells
	}
	for r := range f.nRows {
		for c := range f.nCols {
			out.values[out.offset(r, c)] = f.values[f.offset(r, c)]
		}
	}
	return out
}

// ToRows returns an independent copy of the cells as a slice of rows.
func (f *Flattened[T]) ToRows() [][]T {
	rows := make([][]T, f.nRows)
	cells := f.Clone().values
	for r := range rows {
		start, end := r*f.nCols, (r+1)*f.nCols
		rows[r] = cells[start:end:end] // capped, so append cannot reach the next row
	}
	return rows
}

// BFS yields every cell that can be reached from start through passable cells,
// with the smallest number of moves it takes. Cells come in order of distance,
// beginning with start itself at 0. It yields nothing if start is out of range.
//
// passable is called at most once per cell, with its position and value. It is
// not called for start, which always counts as passable.
//
// Time and memory: O(rows*columns).
func (f *Flattened[T]) BFS(
	start Pos,
	moves Moves,
	passable func(pos Pos, value T) bool,
) iter.Seq2[Pos, int] {
	return func(yield func(Pos, int) bool) {
		if !f.InBounds(start.Row, start.Col) {
			return
		}
		seen := make([]bool, f.Len())
		seen[f.cellNumber(start)] = true
		// All cells in current are equally far from start; next is one move further.
		current, next := []Pos{start}, []Pos(nil)
		for distance := 0; len(current) > 0; distance++ {
			for _, pos := range current {
				if !yield(pos, distance) {
					return
				}
				for neighbor, value := range f.reachable(pos, moves) {
					i := f.cellNumber(neighbor)
					if seen[i] {
						continue
					}
					seen[i] = true
					if passable(neighbor, value) {
						next = append(next, neighbor)
					}
				}
			}
			current, next = next, current[:0]
		}
	}
}

// ShortestPath returns the cheapest path between two cells, both included, and
// its total cost. If several paths are equally cheap, it returns one of them. A
// path from a cell to itself is that one cell and costs 0.
//
// cost returns the cost of a move between two adjacent cells, given the value of
// the cell moved to, and false if the move is not allowed. It may be called for
// the same move in both directions, and the two may differ.
//
// It returns ErrNoPath if the target cannot be reached, ErrOutOfRowsRange
// or ErrOutOfColumnsRange if either cell is outside the grid,
// ErrInvalidCost if cost returns a negative number or NaN for an allowed move,
// and ErrCostOverflow if a total does not fit in C.
//
// It uses Dijkstra's algorithm. With n = rows*columns, time is O(n log n) and
// memory O(n).
func (f *Flattened[T]) ShortestPath[C Cost](
	from, to Pos,
	moves Moves,
	cost func(from, to Pos, value T) (C, bool),
) ([]Pos, C, error) {
	for _, pos := range []Pos{from, to} {
		if _, err := f.GetCell(pos.Row, pos.Col); err != nil {
			return nil, 0, err
		}
	}

	open := tree.NewIndexedHeap(
		func(a, b *step[C]) bool { return a.total < b.total },
		func(s *step[C], i int) { s.heapIndex = i },
	)
	reached := make([]*step[C], f.Len())
	start := &step[C]{pos: from}
	reached[f.cellNumber(from)] = start
	open.Push(start)

	for {
		// The cheapest open step is final: any other way to it costs at least as much.
		current, ok := open.Pop()
		if !ok {
			return nil, 0, ErrNoPath
		}
		if current.pos == to {
			return current.path(), current.total, nil
		}
		for pos, value := range f.reachable(current.pos, moves) {
			moveCost, allowed := cost(current.pos, pos, value)
			if !allowed {
				continue
			}
			if valid := moveCost >= 0; !valid { // NaN is not >= 0, but not < 0 either
				return nil, 0, ErrInvalidCost
			}
			total := current.total + moveCost
			if total < current.total {
				return nil, 0, ErrCostOverflow
			}
			i := f.cellNumber(pos)
			known := reached[i]
			if known == nil {
				reached[i] = &step[C]{pos: pos, prev: current, total: total}
				open.Push(reached[i])
				continue
			}
			if total < known.total {
				// Take it out before changing total, which the heap is ordered by.
				open.Remove(known.heapIndex)
				known.prev, known.total = current, total
				open.Push(known)
			}
		}
	}
}

func (f *Flattened[T]) neighbors(rowIndex, colIndex int, steps []Pos) iter.Seq2[Pos, T] {
	return func(yield func(Pos, T) bool) {
		if !f.InBounds(rowIndex, colIndex) {
			return
		}
		for _, step := range steps {
			pos := Pos{Row: rowIndex + step.Row, Col: colIndex + step.Col}
			if !f.InBounds(pos.Row, pos.Col) {
				continue
			}
			if !yield(pos, f.values[f.offset(pos.Row, pos.Col)]) {
				return
			}
		}
	}
}

// reachable yields the cells one move away from pos.
func (f *Flattened[T]) reachable(pos Pos, moves Moves) iter.Seq2[Pos, T] {
	if moves == WithDiagonals {
		return f.Neighbors8(pos.Row, pos.Col)
	}
	return f.Neighbors4(pos.Row, pos.Col)
}

// index checks a row and column and returns their offset in values.
func (f *Flattened[T]) index(r, c int) (int, error) {
	if r < 0 || r >= f.nRows {
		return 0, ErrOutOfRowsRange
	}
	if c < 0 || c >= f.nCols {
		return 0, ErrOutOfColumnsRange
	}
	return f.offset(r, c), nil
}

// offset returns the position of a cell in values, without bounds checks.
func (f *Flattened[T]) offset(r, c int) int {
	return r*f.rowStep + c*f.colStep
}

// cellNumber returns the number of a cell, counting row by row. Unlike offset, it
// is always below Len, also in a view.
func (f *Flattened[T]) cellNumber(pos Pos) int {
	return pos.Row*f.nCols + pos.Col
}

// path returns the positions from the start to s.
func (s *step[C]) path() []Pos {
	var positions []Pos
	for ; s != nil; s = s.prev {
		positions = append(positions, s.pos)
	}
	slices.Reverse(positions)
	return positions
}

// checkDimensions reports whether a grid of this size can be addressed.
func checkDimensions(rows, columns int) error {
	if rows < 0 || columns < 0 {
		return ErrNegativeDimension
	}
	if columns != 0 && rows > math.MaxInt/columns {
		return ErrTooLarge
	}
	return nil
}

// newFlattened requires rows and columns to be non-negative and their product to
// fit in an int.
func newFlattened[T any](rows, columns int) *Flattened[T] {
	return &Flattened[T]{
		nRows:   rows,
		nCols:   columns,
		rowStep: columns,
		colStep: 1,
		values:  make([]T, rows*columns),
	}
}
