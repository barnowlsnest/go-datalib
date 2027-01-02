package grid

import (
	"iter"
	"math"
	"math/bits"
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
			g, err := FromRows(tt.rows)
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
			g, err := FromRows(tt.rows)
			s.Require().ErrorIs(err, ErrUnequalRows)
			s.Require().Nil(g)
		})
	}
}

// Cells of type struct{} take no memory, so rows this long can be built.
func (s *FlattenedTestSuite) TestFromRows_TooLarge() {
	row := make([]struct{}, math.MaxInt)
	g, err := FromRows([][]struct{}{row, row})
	s.Require().ErrorIs(err, ErrTooLarge)
	s.Require().Nil(g)
}

func (s *FlattenedTestSuite) TestFromRows_CopiesInput() {
	rows := [][]int{{1, 2}, {3, 4}}
	g, err := FromRows(rows)
	s.Require().NoError(err)

	rows[0][0] = 99
	s.requireCell(g, 0, 0, 1)
	s.Require().NoError(g.SetCell(1, 1, 77))
	s.Equal(4, rows[1][1])
}

func (s *FlattenedTestSuite) TestFromSlice() {
	values := []int{1, 2, 3, 4, 5, 6}
	g, err := FromSlice(2, 3, values)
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
	g, err := FromSlice[int](0, 3, nil)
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
			g, err := FromSlice(tt.rows, tt.columns, tt.values)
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
