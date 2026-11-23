//go:build darwin && arm64

package pure

import (
	"fmt"
	"math"

	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// TableColumnSpec describes one column in the curated [Table] layout.
type TableColumnSpec struct {
	Header View
	Cell   func(row int) View
}

// TableColumn constructs a column from a header and a zero-based row callback.
func TableColumn(header View, cell func(row int) View) TableColumnSpec {
	return TableColumnSpec{Header: header, Cell: cell}
}

// Table arranges rows and columns using equal-width flexible cells. A nonnil
// Cell callback runs once per row at construction, in row-major order.
func Table(rows int, columns ...TableColumnSpec) View {
	rows = max(0, rows)
	children := make([]Viewable, 0, rows+2)
	if len(columns) != 0 {
		headers := make([]Viewable, 0, len(columns))
		for _, column := range columns {
			headers = append(headers, stretchTableCell(column.Header))
		}
		children = append(children, HStack(headers...).Spacing(12), Divider())
	}
	for row := range rows {
		cells := make([]Viewable, 0, len(columns))
		for _, column := range columns {
			cell := Empty()
			if column.Cell != nil {
				cell = column.Cell(row)
			}
			cells = append(cells, stretchTableCell(cell))
		}
		children = append(children, HStack(cells...).Spacing(12))
	}
	return VStack(children...).Spacing(0).View
}

func stretchTableCell(cell View) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		value, err := cell.Materialize(s)
		if err != nil {
			return nil, err
		}
		center, err := AlignCenter.materialize(s)
		if err != nil {
			return nil, err
		}
		limit := math.Inf(1)
		out, err := s.lib.FrameMinWidth(value, nil, nil, &limit, nil, nil, nil, center)
		if err != nil {
			return nil, fmt.Errorf("pure: table cell frame: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
