package grid

import (
	"iter"
	"math"
	"math/bits"
	"math/rand/v2"
	"testing"
	"time"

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

// subGrid returns a view of g that must be valid.
func (s *FlattenedTestSuite) subGrid(g *Flattened[int], row, column, rows, columns int) *Flattened[int] {
	s.T().Helper()
	sub, err := g.SubGrid(row, column, rows, columns)
	s.Require().NoError(err)

	return sub
}

// requireNeighbors checks the positions, and that each value is the one its
// position holds in g.
func (s *FlattenedTestSuite) requireNeighbors(g *Flattened[int], seq iter.Seq2[Pos, int], want []Pos) {
	s.T().Helper()
	got := make([]Pos, 0)
	for pos, value := range seq {
		s.requireCell(g, pos.Row, pos.Col, value)
		got = append(got, pos)
	}
	s.Require().Equal(want, got)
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
		"Column ascending": {
			seq:  g.Column(1, true),
			want: []cell{{0, 1}, {1, 11}, {2, 21}},
		},
		"Column descending": {
			seq:  g.Column(1, false),
			want: []cell{{2, 21}, {1, 11}, {0, 1}},
		},
		"Column ascending, bad column": {
			seq:  g.Column(2, true),
			want: []cell{},
		},
		"Column descending, bad column": {
			seq:  g.Column(-1, false),
			want: []cell{},
		},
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

func (s *FlattenedTestSuite) TestFromRows() {
	tests := map[string]struct {
		rows    [][]int
		columns int
		want    []int
	}{
		"rectangular": {
			rows:    [][]int{{1, 2, 3}, {4, 5, 6}},
			columns: 3,
			want:    []int{1, 2, 3, 4, 5, 6},
		},
		"nil": {
			rows:    nil,
			columns: 0,
			want:    []int{},
		},
		"rows without columns": {
			rows:    [][]int{{}, nil},
			columns: 0,
			want:    []int{},
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g, err := WithRows(tt.rows)
			s.Require().NoError(err)
			s.Equal(len(tt.rows), g.Rows())
			s.Equal(tt.columns, g.Cols())
			s.Equal(tt.want, g.values)
		})
	}
}

func (s *FlattenedTestSuite) TestFromRows_UnequalRows() {
	tests := map[string]struct{ rows [][]int }{
		"shorter row": {rows: [][]int{{1, 2}, {3}}},
		"longer row":  {rows: [][]int{{1, 2}, {3, 4, 5}}},
		"empty first": {rows: [][]int{{}, {1}}},
		"nil last":    {rows: [][]int{{1}, nil}},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g, err := WithRows(tt.rows)
			s.Require().ErrorIs(err, ErrUnequalRows)
			s.Require().Nil(g)
		})
	}
}

// Cells of type struct{} take no memory, so rows this long can be built.
func (s *FlattenedTestSuite) TestFromRows_TooLarge() {
	row := make([]struct{}, math.MaxInt)
	g, err := WithRows([][]struct{}{row, row})
	s.Require().ErrorIs(err, ErrTooLarge)
	s.Require().Nil(g)
}

func (s *FlattenedTestSuite) TestFromRows_CopiesInput() {
	rows := [][]int{{1, 2}, {3, 4}}
	g, err := WithRows(rows)
	s.Require().NoError(err)

	rows[0][0] = 99
	s.requireCell(g, 0, 0, 1)
	s.Require().NoError(g.SetCell(1, 1, 77))
	s.Equal(4, rows[1][1])
}

func (s *FlattenedTestSuite) TestFromSlice() {
	values := []int{1, 2, 3, 4, 5, 6}
	g, err := WithSlice(2, 3, values)
	s.Require().NoError(err)
	s.Equal(2, g.Rows())
	s.Equal(3, g.Cols())
	s.Equal([][]int{{1, 2, 3}, {4, 5, 6}}, g.ToRows())

	values[0] = 99
	s.requireCell(g, 0, 0, 1)
	s.Require().NoError(g.SetCell(1, 2, 77))
	s.Equal(6, values[5])
}

func (s *FlattenedTestSuite) TestFromSlice_Empty() {
	g, err := WithSlice[int](0, 3, nil)
	s.Require().NoError(err)
	s.Equal(0, g.Rows())
	s.Equal(3, g.Cols())
	s.Equal(0, g.Len())
}

func (s *FlattenedTestSuite) TestFromSlice_Invalid() {
	tests := map[string]struct {
		rows, columns int
		values        []int
		want          error
	}{
		"too few values":   {rows: 2, columns: 2, values: []int{1, 2, 3}, want: ErrSizeMismatch},
		"too many values":  {rows: 1, columns: 2, values: []int{1, 2, 3}, want: ErrSizeMismatch},
		"nil values":       {rows: 1, columns: 1, values: nil, want: ErrSizeMismatch},
		"negative rows":    {rows: -1, columns: 2, values: nil, want: ErrNegativeDimension},
		"both negative":    {rows: -1, columns: -2, values: []int{1, 2}, want: ErrNegativeDimension},
		"product overflow": {rows: math.MaxInt, columns: math.MaxInt, values: []int{1}, want: ErrTooLarge},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g, err := WithSlice(tt.rows, tt.columns, tt.values)
			s.Require().ErrorIs(err, tt.want)
			s.Require().Nil(g)
		})
	}
}

func (s *FlattenedTestSuite) TestInBounds() {
	tests := map[string]struct {
		row, column int
		want        bool
	}{
		"first cell":      {row: 0, column: 0, want: true},
		"last cell":       {row: 1, column: 2, want: true},
		"negative row":    {row: -1, column: 0, want: false},
		"row past end":    {row: 2, column: 0, want: false},
		"negative column": {row: 0, column: -1, want: false},
		"column past end": {row: 0, column: 3, want: false},
	}
	g := s.numbered(2, 3)
	for name, tt := range tests {
		s.Run(name, func() {
			s.Equal(tt.want, g.InBounds(tt.row, tt.column))
		})
	}
	s.True(g.Transposed().InBounds(2, 1))
	s.False(g.Transposed().InBounds(1, 2))
	s.False(s.numbered(0, 0).InBounds(0, 0))
}

func (s *FlattenedTestSuite) TestFill() {
	g := s.numbered(2, 3)
	t := g.Transposed()
	clone := g.Clone()

	g.Fill(7)
	s.Equal([][]int{{7, 7, 7}, {7, 7, 7}}, g.ToRows())
	s.Equal([][]int{{7, 7}, {7, 7}, {7, 7}}, t.ToRows())
	s.Equal([][]int{{0, 1, 2}, {10, 11, 12}}, clone.ToRows())
	s.NotPanics(func() { s.numbered(0, 0).Fill(7) })
}

func (s *FlattenedTestSuite) TestAll_YieldsRowByRow() {
	g := s.numbered(2, 3)
	tests := map[string]struct {
		grid       *Flattened[int]
		wantPos    []Pos
		wantValues []int
	}{
		"original": {
			grid: g,
			wantPos: []Pos{
				{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 0, Col: 2},
				{Row: 1, Col: 0}, {Row: 1, Col: 1}, {Row: 1, Col: 2},
			},
			wantValues: []int{0, 1, 2, 10, 11, 12},
		},
		"transposed": {
			grid: g.Transposed(),
			wantPos: []Pos{
				{Row: 0, Col: 0}, {Row: 0, Col: 1},
				{Row: 1, Col: 0}, {Row: 1, Col: 1},
				{Row: 2, Col: 0}, {Row: 2, Col: 1},
			},
			wantValues: []int{0, 10, 1, 11, 2, 12},
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			var positions []Pos
			var values []int
			for pos, value := range tt.grid.All() {
				positions = append(positions, pos)
				values = append(values, value)
			}
			s.Equal(tt.wantPos, positions)
			s.Equal(tt.wantValues, values)
		})
	}
}

func (s *FlattenedTestSuite) TestAll_StopsEarly() {
	var visited []Pos
	for pos := range s.numbered(2, 3).All() {
		visited = append(visited, pos)
		if pos.Row == 1 {
			break
		}
	}
	s.Equal([]Pos{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 0, Col: 2}, {Row: 1, Col: 0}}, visited)
}

// The largest row count checks that All does not loop over rows without cells.
func (s *FlattenedTestSuite) TestAll_NoCells() {
	tests := map[string]struct{ rows, columns int }{
		"empty":      {rows: 0, columns: 0},
		"no rows":    {rows: 0, columns: math.MaxInt},
		"no columns": {rows: math.MaxInt, columns: 0},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g, err := NewFlattened[int](tt.rows, tt.columns)
			s.Require().NoError(err)
			for pos := range g.All() {
				s.Fail("unexpected cell", "%v", pos)
			}
		})
	}
}

func (s *FlattenedTestSuite) TestToRows() {
	g := s.numbered(2, 3)
	tests := map[string]struct {
		grid *Flattened[int]
		want [][]int
	}{
		"original":   {grid: g, want: [][]int{{0, 1, 2}, {10, 11, 12}}},
		"transposed": {grid: g.Transposed(), want: [][]int{{0, 10}, {1, 11}, {2, 12}}},
		"no rows":    {grid: s.numbered(0, 3), want: [][]int{}},
		"no columns": {grid: s.numbered(2, 0), want: [][]int{{}, {}}},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			s.Equal(tt.want, tt.grid.ToRows())
		})
	}
}

func (s *FlattenedTestSuite) TestToRows_IsIndependent() {
	g := s.numbered(2, 2)
	rows := g.ToRows()

	rows[0][0] = 99
	s.requireCell(g, 0, 0, 0)

	rows[0] = append(rows[0], 55)
	s.Equal([]int{99, 1, 55}, rows[0])
	s.Equal([]int{10, 11}, rows[1])
}

// Without an early return, Clone would loop over every one of these rows.
func (s *FlattenedTestSuite) TestClone_ManyRowsWithoutColumns() {
	g, err := NewFlattened[int](math.MaxInt, 0)
	s.Require().NoError(err)
	s.Eventually(func() bool {
		clone := g.Clone()
		return clone.Rows() == math.MaxInt && clone.Cols() == 0 && clone.Len() == 0
	}, 2*time.Second, time.Millisecond)
}

func (s *FlattenedTestSuite) TestNeighbors() {
	tests := map[string]struct {
		rows, columns int
		at            Pos
		want4         []Pos
		want8         []Pos
	}{
		"middle": {
			rows:    3,
			columns: 3,
			at:      Pos{Row: 1, Col: 1},
			want4:   []Pos{{Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 2}, {Row: 2, Col: 1}},
			want8: []Pos{
				{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 0, Col: 2},
				{Row: 1, Col: 0}, {Row: 1, Col: 2},
				{Row: 2, Col: 0}, {Row: 2, Col: 1}, {Row: 2, Col: 2},
			},
		},
		"top left corner": {
			rows:    3,
			columns: 3,
			at:      Pos{Row: 0, Col: 0},
			want4:   []Pos{{Row: 0, Col: 1}, {Row: 1, Col: 0}},
			want8:   []Pos{{Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 1}},
		},
		"bottom right corner": {
			rows:    3,
			columns: 3,
			at:      Pos{Row: 2, Col: 2},
			want4:   []Pos{{Row: 1, Col: 2}, {Row: 2, Col: 1}},
			want8:   []Pos{{Row: 1, Col: 1}, {Row: 1, Col: 2}, {Row: 2, Col: 1}},
		},
		"right edge": {
			rows:    3,
			columns: 2,
			at:      Pos{Row: 1, Col: 1},
			want4:   []Pos{{Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 2, Col: 1}},
			want8: []Pos{
				{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 1, Col: 0},
				{Row: 2, Col: 0}, {Row: 2, Col: 1},
			},
		},
		"single cell": {
			rows:    1,
			columns: 1,
			at:      Pos{Row: 0, Col: 0},
			want4:   []Pos{},
			want8:   []Pos{},
		},
		"just outside": {
			rows:    3,
			columns: 3,
			at:      Pos{Row: -1, Col: 1},
			want4:   []Pos{},
			want8:   []Pos{},
		},
		"column past end": {
			rows:    3,
			columns: 3,
			at:      Pos{Row: 1, Col: 3},
			want4:   []Pos{},
			want8:   []Pos{},
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g := s.numbered(tt.rows, tt.columns)
			s.requireNeighbors(g, g.Neighbors4(tt.at.Row, tt.at.Col), tt.want4)
			s.requireNeighbors(g, g.Neighbors8(tt.at.Row, tt.at.Col), tt.want8)
		})
	}
}

func (s *FlattenedTestSuite) TestNeighbors_StopEarly() {
	g := s.numbered(3, 3)
	tests := map[string]struct {
		seq  iter.Seq2[Pos, int]
		want Pos
	}{
		"Neighbors4": {seq: g.Neighbors4(1, 1), want: Pos{Row: 0, Col: 1}},
		"Neighbors8": {seq: g.Neighbors8(1, 1), want: Pos{Row: 0, Col: 0}},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			visited := make([]Pos, 0, 1)
			for pos := range tt.seq {
				visited = append(visited, pos)
				break
			}
			s.Equal([]Pos{tt.want}, visited)
		})
	}
}

func (s *FlattenedTestSuite) TestNeighbors_StayInsideViews() {
	g := s.numbered(4, 5)

	sub := s.subGrid(g, 1, 1, 2, 2)
	s.requireNeighbors(sub, sub.Neighbors4(0, 0), []Pos{{Row: 0, Col: 1}, {Row: 1, Col: 0}})
	s.requireNeighbors(sub, sub.Neighbors8(0, 0), []Pos{{Row: 0, Col: 1}, {Row: 1, Col: 0}, {Row: 1, Col: 1}})

	t := g.Transposed()
	s.requireNeighbors(t, t.Neighbors4(4, 3), []Pos{{Row: 3, Col: 3}, {Row: 4, Col: 2}})
}

func (s *FlattenedTestSuite) TestSubGrid_Cells() {
	g := s.numbered(4, 5)
	tests := map[string]struct {
		grid *Flattened[int]
		want [][]int
	}{
		"middle": {
			grid: s.subGrid(g, 1, 2, 2, 2),
			want: [][]int{{12, 13}, {22, 23}},
		},
		"bottom right corner": {
			grid: s.subGrid(g, 2, 3, 2, 2),
			want: [][]int{{23, 24}, {33, 34}},
		},
		"single cell": {
			grid: s.subGrid(g, 3, 4, 1, 1),
			want: [][]int{{34}},
		},
		"whole grid": {
			grid: s.subGrid(g, 0, 0, 4, 5),
			want: g.ToRows(),
		},
		"nested": {
			grid: s.subGrid(s.subGrid(g, 1, 1, 3, 3), 1, 1, 2, 2),
			want: [][]int{{22, 23}, {32, 33}},
		},
		"of transposed": {
			grid: s.subGrid(g.Transposed(), 2, 1, 2, 3),
			want: [][]int{{12, 22, 32}, {13, 23, 33}},
		},
		"then transposed": {
			grid: s.subGrid(g, 1, 2, 2, 3).Transposed(),
			want: [][]int{{12, 22}, {13, 23}, {14, 24}},
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			s.Equal(len(tt.want), tt.grid.Rows())
			s.Equal(len(tt.want[0]), tt.grid.Cols())
			s.Equal(len(tt.want)*len(tt.want[0]), tt.grid.Len())
			s.Equal(tt.want, tt.grid.ToRows())
		})
	}
}

func (s *FlattenedTestSuite) TestSubGrid_Iterators() {
	sub := s.subGrid(s.numbered(4, 5), 1, 2, 2, 2)
	s.Equal([]cell{{0, 22}, {1, 23}}, collect(sub.Row(1, true)))
	s.Equal([]cell{{1, 23}, {0, 22}}, collect(sub.Row(1, false)))
	s.Equal([]cell{{0, 13}, {1, 23}}, collect(sub.Column(1, true)))
	s.Equal([]cell{{1, 23}, {0, 13}}, collect(sub.Column(1, false)))

	values := make([]int, 0)
	for _, value := range sub.All() {
		values = append(values, value)
	}
	s.Equal([]int{12, 13, 22, 23}, values)
}

func (s *FlattenedTestSuite) TestSubGrid_CannotReachOutsideCells() {
	sub := s.subGrid(s.numbered(4, 5), 1, 1, 2, 2)
	_, err := sub.GetCell(0, 2)
	s.Require().ErrorIs(err, ErrOutOfColumnsRange)
	s.Require().ErrorIs(sub.SetCell(2, 0, 99), ErrOutOfRowsRange)
	s.False(sub.InBounds(-1, 0))
}

func (s *FlattenedTestSuite) TestSubGrid_SharesCells() {
	g := s.numbered(3, 3)
	sub := s.subGrid(g, 1, 1, 2, 2)

	s.Require().NoError(sub.SetCell(0, 1, 77))
	s.requireCell(g, 1, 2, 77)
	s.Require().NoError(g.SetCell(2, 1, 88))
	s.requireCell(sub, 1, 0, 88)
}

func (s *FlattenedTestSuite) TestSubGrid_FillChangesOnlyItsCells() {
	tests := map[string]struct {
		view func(g *Flattened[int]) *Flattened[int]
		want [][]int
	}{
		"block": {
			view: func(g *Flattened[int]) *Flattened[int] { return s.subGrid(g, 0, 1, 2, 2) },
			want: [][]int{{0, 7, 7}, {10, 7, 7}, {20, 21, 22}},
		},
		"single column": {
			view: func(g *Flattened[int]) *Flattened[int] { return s.subGrid(g, 0, 1, 3, 1) },
			want: [][]int{{0, 7, 2}, {10, 7, 12}, {20, 7, 22}},
		},
		"whole rows": {
			view: func(g *Flattened[int]) *Flattened[int] { return s.subGrid(g, 1, 0, 2, 3) },
			want: [][]int{{0, 1, 2}, {7, 7, 7}, {7, 7, 7}},
		},
		"transposed block": {
			view: func(g *Flattened[int]) *Flattened[int] { return s.subGrid(g, 1, 0, 2, 2).Transposed() },
			want: [][]int{{0, 1, 2}, {7, 7, 12}, {7, 7, 22}},
		},
		"no cells": {
			view: func(g *Flattened[int]) *Flattened[int] { return s.subGrid(g, 1, 1, 0, 2) },
			want: [][]int{{0, 1, 2}, {10, 11, 12}, {20, 21, 22}},
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g := s.numbered(3, 3)
			tt.view(g).Fill(7)
			s.Equal(tt.want, g.ToRows())
		})
	}
}

func (s *FlattenedTestSuite) TestSubGrid_CloneIsIndependentAndCompact() {
	g := s.numbered(4, 5)
	clone := s.subGrid(g, 1, 2, 2, 2).Clone()
	s.Equal([]int{12, 13, 22, 23}, clone.values)

	s.Require().NoError(clone.SetCell(0, 0, 99))
	s.requireCell(g, 1, 2, 12)
}

func (s *FlattenedTestSuite) TestSubGrid_Empty() {
	tests := map[string]struct{ row, column, rows, columns int }{
		"no rows":            {row: 1, column: 1, rows: 0, columns: 2},
		"no columns":         {row: 1, column: 1, rows: 2, columns: 0},
		"at the far corner":  {row: 3, column: 3, rows: 0, columns: 0},
		"below the last row": {row: 3, column: 0, rows: 0, columns: 3},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			sub := s.subGrid(s.numbered(3, 3), tt.row, tt.column, tt.rows, tt.columns)
			s.Equal(tt.rows, sub.Rows())
			s.Equal(tt.columns, sub.Cols())
			s.Equal(0, sub.Len())
			s.Equal(0, sub.Clone().Len())
			s.Equal(0, sub.Transposed().Len())
		})
	}
}

func (s *FlattenedTestSuite) TestSubGrid_Invalid() {
	tests := map[string]struct {
		row, column, rows, columns int
		want                       error
	}{
		"negative row count":    {row: 0, column: 0, rows: -1, columns: 1, want: ErrNegativeDimension},
		"negative column count": {row: 0, column: 0, rows: 1, columns: -1, want: ErrNegativeDimension},
		"negative row":          {row: -1, column: 0, rows: 1, columns: 1, want: ErrOutOfRowsRange},
		"negative column":       {row: 0, column: -1, rows: 1, columns: 1, want: ErrOutOfColumnsRange},
		"too many rows":         {row: 1, column: 0, rows: 3, columns: 1, want: ErrOutOfRowsRange},
		"too many columns":      {row: 0, column: 1, rows: 1, columns: 3, want: ErrOutOfColumnsRange},
		"empty past the end":    {row: 4, column: 0, rows: 0, columns: 0, want: ErrOutOfRowsRange},
		"row sum overflows":     {row: 1, column: 0, rows: math.MaxInt, columns: 1, want: ErrOutOfRowsRange},
		"column sum overflows":  {row: 0, column: math.MaxInt, rows: 1, columns: 1, want: ErrOutOfColumnsRange},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			sub, err := s.numbered(3, 3).SubGrid(tt.row, tt.column, tt.rows, tt.columns)
			s.Require().ErrorIs(err, tt.want)
			s.Require().Nil(sub)
		})
	}
}

type PathTestSuite struct {
	suite.Suite
}

func TestPathTestSuite(t *testing.T) {
	suite.Run(t, new(PathTestSuite))
}

// parse returns a grid with one cell per character.
func (s *PathTestSuite) parse(lines ...string) *Flattened[byte] {
	s.T().Helper()
	rows := make([][]byte, 0, len(lines))
	for _, line := range lines {
		rows = append(rows, []byte(line))
	}
	g, err := WithRows(rows)
	s.Require().NoError(err)

	return g
}

// requireConnected checks that each move of path goes to an adjacent cell and
// that the costs of its moves add up to total.
func (s *PathTestSuite) requireConnected(g *Flattened[byte], path []Pos, moves Moves, total int) {
	s.T().Helper()
	sum := 0
	for i := 1; i < len(path); i++ {
		adjacent := false
		for pos, value := range g.reachable(path[i-1], moves) {
			if pos == path[i] {
				adjacent = true
				cost, ok := rowChangeCost(path[i-1], pos, value)
				s.Require().True(ok)
				sum += cost
			}
		}
		s.Require().True(adjacent, "%v to %v", path[i-1], path[i])
	}
	s.Require().Equal(total, sum)
}

func open(_ Pos, value byte) bool {
	return value != '#'
}

// digitCost is the digit in the cell moved to; '#' is a wall.
func digitCost(_, _ Pos, value byte) (int, bool) {
	return int(value) - '0', value != '#'
}

// rowChangeCost is digitCost plus 5 for a move to another row. The first way
// found to a cell is then not always the cheapest.
func rowChangeCost(from, to Pos, value byte) (int, bool) {
	cost, ok := digitCost(from, to, value)
	if from.Row != to.Row {
		cost += 5
	}

	return cost, ok
}

func (s *PathTestSuite) TestBFS_Distances() {
	tests := map[string]struct {
		lines []string
		start Pos
		moves Moves
		want  []string // distances; '.' is a cell that is not yielded
	}{
		"open grid": {
			lines: []string{"...", "...", "..."},
			start: Pos{Row: 1, Col: 1},
			moves: Orthogonal,
			want:  []string{"212", "101", "212"},
		},
		"open grid, diagonals": {
			lines: []string{"...", "...", "..."},
			start: Pos{Row: 1, Col: 1},
			moves: WithDiagonals,
			want:  []string{"111", "101", "111"},
		},
		"around a wall": {
			lines: []string{".#.", ".#.", "..."},
			start: Pos{Row: 0, Col: 0},
			moves: Orthogonal,
			want:  []string{"0.6", "1.5", "234"},
		},
		"closed region": {
			lines: []string{"..#.", "..#.", "###."},
			start: Pos{Row: 0, Col: 0},
			moves: Orthogonal,
			want:  []string{"01..", "12..", "...."},
		},
		"start is a wall": {
			lines: []string{"#.."},
			start: Pos{Row: 0, Col: 0},
			moves: Orthogonal,
			want:  []string{"012"},
		},
		"start out of range": {
			lines: []string{"..."},
			start: Pos{Row: 0, Col: 3},
			moves: Orthogonal,
			want:  []string{"..."},
		},
		"empty grid": {
			lines: nil,
			start: Pos{Row: 0, Col: 0},
			moves: Orthogonal,
			want:  nil,
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			g := s.parse(tt.lines...)
			got := g.Clone()
			got.Fill('.')
			last := 0
			for pos, distance := range g.BFS(tt.start, tt.moves, open) {
				s.Require().GreaterOrEqual(distance, last, "nearest first")
				last = distance
				before, err := got.GetCell(pos.Row, pos.Col)
				s.Require().NoError(err)
				s.Require().Equal(byte('.'), before, "%v yielded twice", pos)
				s.Require().NoError(got.SetCell(pos.Row, pos.Col, '0'+byte(distance)))
			}
			s.Equal(s.parse(tt.want...), got)
		})
	}
}

func (s *PathTestSuite) TestBFS_StopsEarlyAndRestarts() {
	seq := s.parse("....").BFS(Pos{}, Orthogonal, open)
	for range 2 {
		var got []Pos
		for pos, distance := range seq {
			got = append(got, pos)
			if distance == 1 {
				break
			}
		}
		s.Equal([]Pos{{Row: 0, Col: 0}, {Row: 0, Col: 1}}, got)
	}
}

func (s *PathTestSuite) TestBFS_AsksOncePerCell() {
	calls := map[Pos]int{}
	for range s.parse("...", ".#.", "...").BFS(Pos{}, WithDiagonals, func(pos Pos, value byte) bool {
		calls[pos]++
		return open(pos, value)
	}) {
		continue
	}
	s.Len(calls, 8)
	for pos, n := range calls {
		s.Equal(1, n, "%v", pos)
	}
}

func (s *PathTestSuite) TestShortestPath() {
	tests := map[string]struct {
		lines []string
		from  Pos
		to    Pos
		moves Moves
		want  []Pos
		total int
	}{
		"same cell": {
			lines: []string{"9"},
			moves: Orthogonal,
			want:  []Pos{{Row: 0, Col: 0}},
			total: 0,
		},
		"cheaper detour": {
			lines: []string{"191", "111"},
			to:    Pos{Row: 0, Col: 2},
			moves: Orthogonal,
			want: []Pos{
				{Row: 0, Col: 0}, {Row: 1, Col: 0}, {Row: 1, Col: 1}, {Row: 1, Col: 2}, {Row: 0, Col: 2},
			},
			total: 4,
		},
		"diagonal": {
			lines: []string{"191", "111"},
			to:    Pos{Row: 0, Col: 2},
			moves: WithDiagonals,
			want:  []Pos{{Row: 0, Col: 0}, {Row: 1, Col: 1}, {Row: 0, Col: 2}},
			total: 2,
		},
		"free moves": {
			lines: []string{"000"},
			from:  Pos{Row: 0, Col: 2},
			moves: Orthogonal,
			want:  []Pos{{Row: 0, Col: 2}, {Row: 0, Col: 1}, {Row: 0, Col: 0}},
			total: 0,
		},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			got, total, err := s.parse(tt.lines...).ShortestPath(tt.from, tt.to, tt.moves, digitCost)
			s.Require().NoError(err)
			s.Equal(tt.want, got)
			s.Equal(tt.total, total)
		})
	}
}

// The end is first reached by one expensive diagonal move, then by two cheap ones.
func (s *PathTestSuite) TestShortestPath_ReplacesExpensiveWay() {
	got, total, err := s.parse("11", "91").ShortestPath(Pos{}, Pos{Row: 1, Col: 1}, WithDiagonals,
		func(from, to Pos, value byte) (int, bool) {
			if from.Row != to.Row && from.Col != to.Col {
				return 10, true
			}
			return digitCost(from, to, value)
		})
	s.Require().NoError(err)
	s.Equal([]Pos{{Row: 0, Col: 0}, {Row: 0, Col: 1}, {Row: 1, Col: 1}}, got)
	s.Equal(2, total)
}

// The cost may depend on the direction of a move: here only going up is allowed.
func (s *PathTestSuite) TestShortestPath_OneWay() {
	g := s.parse("12")
	left, right := Pos{Row: 0, Col: 0}, Pos{Row: 0, Col: 1}
	uphill := func(from, _ Pos, value byte) (float64, bool) {
		height, err := g.GetCell(from.Row, from.Col)
		s.Require().NoError(err)
		return 0.5, value > height
	}

	got, total, err := g.ShortestPath(left, right, Orthogonal, uphill)
	s.Require().NoError(err)
	s.Equal([]Pos{left, right}, got)
	s.InDelta(0.5, total, 0)

	_, _, err = g.ShortestPath(right, left, Orthogonal, uphill)
	s.Require().ErrorIs(err, ErrNoPath)
}

func (s *PathTestSuite) TestShortestPath_Errors() {
	tests := map[string]struct {
		lines []string
		from  Pos
		to    Pos
		want  error
	}{
		"walled off":         {lines: []string{"1#1"}, to: Pos{Row: 0, Col: 2}, want: ErrNoPath},
		"target is a wall":   {lines: []string{"1#"}, to: Pos{Row: 0, Col: 1}, want: ErrNoPath},
		"start out of range": {lines: []string{"11"}, from: Pos{Row: -1, Col: 0}, want: ErrOutOfRowsRange},
		"end out of range":   {lines: []string{"11"}, to: Pos{Row: 0, Col: 2}, want: ErrOutOfColumnsRange},
		"empty grid":         {lines: nil, want: ErrOutOfRowsRange},
		"negative cost":      {lines: []string{"1/"}, to: Pos{Row: 0, Col: 1}, want: ErrInvalidCost},
	}
	for name, tt := range tests {
		s.Run(name, func() {
			got, total, err := s.parse(tt.lines...).ShortestPath(tt.from, tt.to, Orthogonal, digitCost)
			s.Require().ErrorIs(err, tt.want)
			s.Nil(got)
			s.Zero(total)
		})
	}
}

func (s *PathTestSuite) TestShortestPath_NaN() {
	_, _, err := s.parse("11").ShortestPath(Pos{}, Pos{Row: 0, Col: 1}, Orthogonal,
		func(_, _ Pos, _ byte) (float64, bool) { return math.NaN(), true })
	s.Require().ErrorIs(err, ErrInvalidCost)
}

func (s *PathTestSuite) TestShortestPath_Overflow() {
	g := s.parse("111")
	end := Pos{Row: 0, Col: 2}

	_, _, err := g.ShortestPath(Pos{}, end, Orthogonal,
		func(_, _ Pos, _ byte) (int8, bool) { return 100, true })
	s.Require().ErrorIs(err, ErrCostOverflow)

	_, _, err = g.ShortestPath(Pos{}, end, Orthogonal,
		func(_, _ Pos, _ byte) (uint8, bool) { return 200, true })
	s.Require().ErrorIs(err, ErrCostOverflow)
}

// cheapest finds the lowest cost by relaxing every move until nothing changes.
// It returns -1 if there is no path.
func cheapest(g *Flattened[byte], from, to Pos, moves Moves) int {
	totals := map[Pos]int{from: 0}
	for changed := true; changed; {
		changed = false
		for pos := range g.All() {
			total, ok := totals[pos]
			if !ok {
				continue
			}
			for neighbor, value := range g.reachable(pos, moves) {
				cost, allowed := rowChangeCost(pos, neighbor, value)
				known, seen := totals[neighbor]
				if allowed && (!seen || total+cost < known) {
					totals[neighbor] = total + cost
					changed = true
				}
			}
		}
	}
	if total, ok := totals[to]; ok {
		return total
	}

	return -1
}

func (s *PathTestSuite) TestShortestPath_MatchesSimpleModel() {
	rnd := rand.New(rand.NewPCG(1, 2))
	for range 300 {
		rows, columns := 1+rnd.IntN(8), 1+rnd.IntN(8)
		g, err := NewFlattened[byte](rows, columns)
		s.Require().NoError(err)
		for pos := range g.All() {
			s.Require().NoError(g.SetCell(pos.Row, pos.Col, "0123456789###"[rnd.IntN(13)]))
		}
		view := g.Transposed() // steps between cells differ from a plain grid
		from := Pos{Row: rnd.IntN(columns), Col: rnd.IntN(rows)}
		to := Pos{Row: rnd.IntN(columns), Col: rnd.IntN(rows)}
		for _, moves := range []Moves{Orthogonal, WithDiagonals} {
			want := cheapest(view, from, to, moves)
			got, total, err := view.ShortestPath(from, to, moves, rowChangeCost)
			if want < 0 {
				s.Require().ErrorIs(err, ErrNoPath)
				continue
			}
			s.Require().NoError(err)
			s.Require().Equal(want, total)
			s.Require().Equal(from, got[0])
			s.Require().Equal(to, got[len(got)-1])
			s.requireConnected(view, got, moves, total)
		}
	}
}
