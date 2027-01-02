// Package grid provides a 2D grid stored in a flat slice.
package grid

import (
	"errors"
	"iter"
	"math"
)

var (
	ErrOutOfRowsRange    = errors.New("out of rows range")
	ErrOutOfColumnsRange = errors.New("out of columns range")
	ErrNegativeDimension = errors.New("negative dimension")
	ErrTooLarge          = errors.New("grid too large")
)

// Flattened is a rows x columns grid backed by a single slice. Grids returned by
// Transposed share that slice with the original.
type Flattened[T any] struct {
	nRows   int
	nCols   int
	rowStep int // distance in values between adjacent rows
	colStep int // distance in values between adjacent columns
	values  []T
}

// NewFlattened returns a zero-filled grid. It returns ErrNegativeDimension if
// rows or columns is negative, and ErrTooLarge if the number of cells does not
// fit in an int.
func NewFlattened[T any](rows, columns int) (*Flattened[T], error) {
	if rows < 0 || columns < 0 {
		return nil, ErrNegativeDimension
	}
	if columns != 0 && rows > math.MaxInt/columns {
		return nil, ErrTooLarge
	}
	return newFlattened[T](rows, columns), nil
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
	return len(f.values)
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

// Clone returns an independent copy of the grid, stored row by row.
func (f *Flattened[T]) Clone() *Flattened[T] {
	out := newFlattened[T](f.nRows, f.nCols)
	for r := range f.nRows {
		for c := range f.nCols {
			out.values[out.offset(r, c)] = f.values[f.offset(r, c)]
		}
	}
	return out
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
