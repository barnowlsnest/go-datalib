package grid

import (
	"iter"
	"math"
	"math/bits"
	"testing"

	"github.com/stretchr/testify/suite"
)

type FlattenedTestSuite struct {
	suite.Suite
}

func TestFlattenedTestSuite(t *testing.T) {
	suite.Run(t, new(FlattenedTestSuite))
}

// cell is one (index, value) pair yielded by an iterator.
type cell struct {
	index int
	value int
}

func collect(seq iter.Seq2[int, int]) []cell {
	cells := make([]cell, 0)
	for i, v := range seq {
		cells = append(cells, cell{i, v})
	}

	return cells
}

// firstOf stops iterating after the first pair.
func firstOf(seq iter.Seq2[int, int]) []cell {
	cells := make([]cell, 0, 1)
	for i, v := range seq {
		cells = append(cells, cell{i, v})
		break
	}

	return cells
}

// numbered returns a grid where each cell holds row*10 + column.
func (s *FlattenedTestSuite) numbered(rows, columns int) *Flattened[int] {
	s.T().Helper()
	g, err := NewFlattened[int](rows, columns)
	s.Require().NoError(err)
	for r := range rows {
		for c := range columns {
			s.Require().NoError(g.SetCell(r, c, r*10+c))
		}
	}

	return g
}

func (s *FlattenedTestSuite) requireCell(g *Flattened[int], row, column, want int) {
	s.T().Helper()
	got, err := g.GetCell(row, column)
	s.Require().NoError(err)
	s.Require().Equal(want, got, "cell (%d, %d)", row, column)
}

func (s *FlattenedTestSuite) TestNewFlattened_Dimensions() {
	tests := map[string]struct{ rows, columns, length int }{
		"rectangular": {rows: 2, columns: 3, length: 6},
		"single cell": {rows: 1, columns: 1, length: 1},
		"no rows":     {rows: 0, columns: 3, length: 0},
		"no columns":  {rows: 3, columns: 0, length: 0},
		"empty":       {rows: 0, columns: 0, length: 0},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g, err := NewFlattened[int](tt.rows, tt.columns)
			s.Require().NoError(err)
			s.Equal(tt.rows, g.Rows())
			s.Equal(tt.columns, g.Cols())
			s.Equal(tt.length, g.Len())
		})
	}
}

func (s *FlattenedTestSuite) TestNewFlattened_ZeroFilled() {
	g, err := NewFlattened[int](2, 3)
	s.Require().NoError(err)
	for r := range 2 {
		for c := range 3 {
			s.requireCell(g, r, c, 0)
		}
	}
}

func (s *FlattenedTestSuite) TestNewFlattened_NegativeDimension() {
	tests := map[string]struct{ rows, columns int }{
		"negative rows":    {rows: -1, columns: 2},
		"negative columns": {rows: 2, columns: -1},
		"both negative":    {rows: -1, columns: -1},
		"extreme values":   {rows: math.MinInt, columns: math.MaxInt},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g, err := NewFlattened[int](tt.rows, tt.columns)
			s.Require().ErrorIs(err, ErrNegativeDimension)
			s.Require().Nil(g)
		})
	}
}

func (s *FlattenedTestSuite) TestNewFlattened_TooLarge() {
	const (
		half    = 1 << (bits.UintSize / 2) // half*half wraps to 0
		highBit = math.MaxInt/2 + 1        // highBit*2 wraps to a negative number
	)
	tests := map[string]struct{ rows, columns int }{
		"wraps to zero":              {rows: half, columns: half},
		"wraps to negative":          {rows: highBit, columns: 2},
		"wraps to negative, swapped": {rows: 2, columns: highBit},
		"wraps to positive":          {rows: math.MaxInt, columns: math.MaxInt},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			s.NotPanics(func() {
				g, err := NewFlattened[byte](tt.rows, tt.columns)
				s.Require().ErrorIs(err, ErrTooLarge)
				s.Require().Nil(g)
			})
		})
	}
}

// Cells of type struct{} take no memory, so the largest sizes can be built.
func (s *FlattenedTestSuite) TestNewFlattened_LargestAllowed() {
	tests := map[string]struct{ rows, columns, length int }{
		"one column":  {rows: math.MaxInt, columns: 1, length: math.MaxInt},
		"one row":     {rows: 1, columns: math.MaxInt, length: math.MaxInt},
		"two columns": {rows: math.MaxInt / 2, columns: 2, length: math.MaxInt - 1},
		"no columns":  {rows: math.MaxInt, columns: 0, length: 0},
		"no rows":     {rows: 0, columns: math.MaxInt, length: 0},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g, err := NewFlattened[struct{}](tt.rows, tt.columns)
			s.Require().NoError(err)
			s.Require().Equal(tt.length, g.Len())
		})
	}
}

func (s *FlattenedTestSuite) TestSetCell_ChangesOnlyThatCell() {
	g := s.numbered(2, 3)
	s.Require().NoError(g.SetCell(1, 0, 99))

	s.Equal([]cell{{0, 0}, {1, 1}, {2, 2}}, collect(g.Row(0, true)))
	s.Equal([]cell{{0, 99}, {1, 11}, {2, 12}}, collect(g.Row(1, true)))
}

func (s *FlattenedTestSuite) TestCell_OutOfRange() {
	tests := map[string]struct {
		row, column int
		want        error
	}{
		"negative row":       {row: -1, column: 0, want: ErrOutOfRowsRange},
		"row past end":       {row: 2, column: 0, want: ErrOutOfRowsRange},
		"negative column":    {row: 0, column: -1, want: ErrOutOfColumnsRange},
		"column past end":    {row: 0, column: 3, want: ErrOutOfColumnsRange},
		"both, row reported": {row: 2, column: 3, want: ErrOutOfRowsRange},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g := s.numbered(2, 3)
			before := g.Clone()

			got, err := g.GetCell(tt.row, tt.column)
			s.Require().ErrorIs(err, tt.want)
			s.Zero(got)
			s.Require().ErrorIs(g.SetCell(tt.row, tt.column, 99), tt.want)
			s.Equal(before, g)
		})
	}
}

func (s *FlattenedTestSuite) TestRowIterators() {
	g := s.numbered(2, 3)
	tests := map[string]struct {
		seq  iter.Seq2[int, int]
		want []cell
	}{
		"Row ascending": {
			seq:  g.Row(1, true),
			want: []cell{{0, 10}, {1, 11}, {2, 12}},
		},
		"Row descending": {
			seq:  g.Row(1, false),
			want: []cell{{2, 12}, {1, 11}, {0, 10}},
		},
		"Row ascending, bad row": {
			seq:  g.Row(2, true),
			want: []cell{},
		},
		"Row descending, bad row": {
			seq:  g.Row(-1, false),
			want: []cell{},
		},
		"RowAsc from middle": {
			seq:  g.RowAsc(1, 1),
			want: []cell{{1, 11}, {2, 12}},
		},
		"RowAsc from negative": {
			seq:  g.RowAsc(1, -5),
			want: []cell{{0, 10}, {1, 11}, {2, 12}},
		},
		"RowAsc from past the end": {
			seq:  g.RowAsc(1, 3),
			want: []cell{},
		},
		"RowAsc negative row": {
			seq:  g.RowAsc(-1, 0),
			want: []cell{},
		},
		"RowAsc row past the end": {
			seq:  g.RowAsc(2, 0),
			want: []cell{},
		},
		"RowDesc from middle": {
			seq:  g.RowDesc(1, 1),
			want: []cell{{1, 11}, {0, 10}},
		},
		"RowDesc from past the end": {
			seq:  g.RowDesc(1, 9),
			want: []cell{{2, 12}, {1, 11}, {0, 10}},
		},
		"RowDesc from negative": {
			seq:  g.RowDesc(1, -1),
			want: []cell{},
		},
		"RowDesc negative row": {
			seq:  g.RowDesc(-1, 2),
			want: []cell{},
		},
		"RowDesc row past the end": {
			seq:  g.RowDesc(2, 2),
			want: []cell{},
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			s.Equal(tt.want, collect(tt.seq))
		})
	}
}

func (s *FlattenedTestSuite) TestColumnIterators() {
	g := s.numbered(3, 2)
	tests := map[string]struct {
		seq  iter.Seq2[int, int]
		want []cell
	}{
		"ColumnAsc whole": {
			seq:  g.ColumnAsc(1, 0),
			want: []cell{{0, 1}, {1, 11}, {2, 21}},
		},
		"ColumnAsc from middle": {
			seq:  g.ColumnAsc(1, 1),
			want: []cell{{1, 11}, {2, 21}},
		},
		"ColumnAsc from negative": {
			seq:  g.ColumnAsc(1, -5),
			want: []cell{{0, 1}, {1, 11}, {2, 21}},
		},
		"ColumnAsc from past the end": {
			seq:  g.ColumnAsc(1, 3),
			want: []cell{},
		},
		"ColumnAsc negative column": {
			seq:  g.ColumnAsc(-1, 0),
			want: []cell{},
		},
		"ColumnAsc column past the end": {
			seq:  g.ColumnAsc(2, 0),
			want: []cell{},
		},
		"ColumnDesc whole": {
			seq:  g.ColumnDesc(1, 2),
			want: []cell{{2, 21}, {1, 11}, {0, 1}},
		},
		"ColumnDesc from middle": {
			seq:  g.ColumnDesc(1, 1),
			want: []cell{{1, 11}, {0, 1}},
		},
		"ColumnDesc from past the end": {
			seq:  g.ColumnDesc(1, 9),
			want: []cell{{2, 21}, {1, 11}, {0, 1}},
		},
		"ColumnDesc from negative": {
			seq:  g.ColumnDesc(1, -1),
			want: []cell{},
		},
		"ColumnDesc negative column": {
			seq:  g.ColumnDesc(-1, 2),
			want: []cell{},
		},
		"ColumnDesc column past the end": {
			seq:  g.ColumnDesc(2, 2),
			want: []cell{},
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			s.Equal(tt.want, collect(tt.seq))
		})
	}
}

// Breaking out of a range loop panics if the iterator keeps yielding.
func (s *FlattenedTestSuite) TestIterators_StopEarly() {
	g := s.numbered(2, 3)
	s.Equal([]cell{{0, 10}}, firstOf(g.RowAsc(1, 0)))
	s.Equal([]cell{{2, 12}}, firstOf(g.RowDesc(1, 2)))
	s.Equal([]cell{{0, 1}}, firstOf(g.ColumnAsc(1, 0)))
	s.Equal([]cell{{1, 11}}, firstOf(g.ColumnDesc(1, 1)))
}

func (s *FlattenedTestSuite) TestIterators_EmptyGrid() {
	g := s.numbered(0, 0)
	s.Empty(collect(g.Row(0, true)))
	s.Empty(collect(g.Row(0, false)))
	s.Empty(collect(g.ColumnAsc(0, 0)))
	s.Empty(collect(g.ColumnDesc(0, 0)))
}

func (s *FlattenedTestSuite) TestTransposed_SwapsRowsAndColumns() {
	g := s.numbered(2, 3)
	t := g.Transposed()

	s.Equal(3, t.Rows())
	s.Equal(2, t.Cols())
	s.Equal(6, t.Len())
	for r := range 2 {
		for c := range 3 {
			s.requireCell(t, c, r, r*10+c)
		}
	}
	s.Equal([]cell{{0, 2}, {1, 12}}, collect(t.Row(2, true)))
	s.Equal([]cell{{1, 12}, {0, 2}}, collect(t.Row(2, false)))
	s.Equal([]cell{{0, 10}, {1, 11}, {2, 12}}, collect(t.ColumnAsc(1, 0)))
	s.Equal([]cell{{2, 12}, {1, 11}, {0, 10}}, collect(t.ColumnDesc(1, 2)))

	_, err := t.GetCell(0, 2)
	s.Require().ErrorIs(err, ErrOutOfColumnsRange)
	s.Equal(g, t.Transposed())
}

func (s *FlattenedTestSuite) TestTransposed_SharesCells() {
	g := s.numbered(2, 3)
	t := g.Transposed()

	s.Require().NoError(t.SetCell(2, 0, 77))
	s.requireCell(g, 0, 2, 77)
	s.Require().NoError(g.SetCell(1, 0, 88))
	s.requireCell(t, 0, 1, 88)
}

func (s *FlattenedTestSuite) TestClone_IsIndependent() {
	g := s.numbered(2, 3)
	clone := g.Clone()
	s.Equal(g, clone)

	s.Require().NoError(clone.SetCell(0, 0, 77))
	s.requireCell(g, 0, 0, 0)
	s.Require().NoError(g.SetCell(1, 2, 88))
	s.requireCell(clone, 1, 2, 12)
}

func (s *FlattenedTestSuite) TestClone_OfTransposedIsStoredRowByRow() {
	g := s.numbered(2, 3)
	clone := g.Transposed().Clone()

	s.Equal(3, clone.Rows())
	s.Equal(2, clone.Cols())
	s.Equal([]int{0, 10, 1, 11, 2, 12}, clone.values)

	s.Require().NoError(clone.SetCell(2, 1, 99))
	s.requireCell(g, 1, 2, 12)
}

func (s *FlattenedTestSuite) TestClone_EmptyGrid() {
	clone := s.numbered(0, 3).Clone()
	s.Equal(0, clone.Rows())
	s.Equal(3, clone.Cols())
	s.Equal(0, clone.Len())
}
