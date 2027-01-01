package haystack

import (
	"bufio"
	"encoding/json"
	"errors"
	"strings"
)

// Grid is a two dimension data structure of cols and rows.
type Grid struct {
	meta Dict
	cols []Col
	rows []Row
}

// EmptyGrid creates an empty grid.
func EmptyGrid() Grid {
	return Grid{
		meta: Dict{},
		cols: []Col{},
		rows: []Row{},
	}
}

// Meta returns the grid-level metadata
func (grid Grid) Meta() Dict {
	return grid.meta
}

// ColCount returns the count of columns
func (grid Grid) ColCount() int {
	return len(grid.cols)
}

// Cols returns the column objects
func (grid Grid) Cols() []Col {
	return grid.cols
}

// Col returns the column matching the name
func (grid Grid) Col(name string) *Col {
	var colMatch Col
	for i := 0; i < grid.ColCount(); i++ {
		col := grid.ColAt(i)
		if grid.cols[i].name == name {
			colMatch = col
			return &colMatch
		}
	}
	return nil
}

// ColAt returns the column at the index
func (grid Grid) ColAt(index int) Col {
	return grid.cols[index]
}

// Meta returns the grid-level metadata
func (grid Grid) RenameCol(from string, to string) Grid {
	builder := NewGridBuilder()
	builder.AddMeta(grid.meta.items)
	for _, col := range grid.cols {
		if col.name == from {
			builder.AddCol(to, col.meta.items)
		} else {
			builder.AddCol(col.name, col.meta.items)
		}
	}
	for _, row := range grid.rows {
		newItems := map[string]Val{}
		for name, val := range row.items {
			if name == from {
				newItems[to] = val
			} else {
				newItems[name] = val
			}
		}
		builder.AddRowDict(NewDict(newItems))
	}
	return builder.ToGrid()
}

// RowCount returns the count of rows
func (grid Grid) RowCount() int {
	return len(grid.rows)
}

// Rows returns the column objects
func (grid Grid) Rows() []Row {
	return grid.rows
}

// RowAt returns the row at the index
func (grid Grid) RowAt(index int) Row {
	return grid.rows[index]
}

// MarshalJSON represents the object as: {"_kind":"grid","meta":<meta>,"cols":[<col>...],"rows":[<row>...]}
func (grid Grid) MarshalJSON() ([]byte, error) {
	cols := grid.cols
	if cols == nil {
		cols = []Col{}
	}
	rows := grid.rows
	if rows == nil {
		rows = []Row{}
	}
	return json.Marshal(struct {
		Kind string `json:"_kind"`
		Meta Dict   `json:"meta"`
		Cols []Col  `json:"cols"`
		Rows []Row  `json:"rows"`
	}{"grid", grid.meta.Set("ver", NewStr("3.0")), cols, rows})
}

// UnmarshalJSON decodes the Haystack JSON representation of a Grid.
func (grid *Grid) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Grid)
	if !ok {
		return typeError("Grid", val)
	}
	*grid = typed
	return nil
}

func gridFromJSON(obj map[string]interface{}) (Grid, error) {
	meta, metaOk := obj["meta"].(map[string]interface{})
	cols, colsOk := obj["cols"].([]interface{})
	rows, rowsOk := obj["rows"].([]interface{})
	if !metaOk || !colsOk || !rowsOk {
		return EmptyGrid(), errors.New("grid requires a 'meta' object and 'cols' and 'rows' arrays")
	}

	gb := NewGridBuilder()

	metaDict, err := dictFromJSON(meta)
	if err != nil {
		return EmptyGrid(), err
	}
	delete(metaDict.items, "ver")
	gb.AddMetaDict(metaDict)

	for _, jsonCol := range cols {
		col, ok := jsonCol.(map[string]interface{})
		if !ok {
			return EmptyGrid(), errors.New("grid column must be an object")
		}
		name, err := stringField(col, "name")
		if err != nil {
			return EmptyGrid(), err
		}
		colMeta, ok := col["meta"].(map[string]interface{})
		if !ok && col["meta"] != nil {
			return EmptyGrid(), errors.New("grid column 'meta' must be an object")
		}
		colDict, err := dictFromJSON(colMeta)
		if err != nil {
			return EmptyGrid(), err
		}
		gb.AddColDict(name, colDict)
	}

	for _, jsonRow := range rows {
		row, ok := jsonRow.(map[string]interface{})
		if !ok {
			return EmptyGrid(), errors.New("grid row must be an object")
		}
		rowDict, err := dictFromJSON(row)
		if err != nil {
			return EmptyGrid(), err
		}
		gb.AddRowDict(rowDict)
	}

	return gb.ToGrid(), nil
}

// ToZinc representes the object as:
//
//	ver:"3.0" <meta>
//	<col1>, <col2>, ...
//	<row1>
//	<row2>
//	...
func (grid Grid) ToZinc() string {
	builder := new(strings.Builder)
	out := bufio.NewWriter(builder)
	grid.WriteZincTo(out, 0)
	out.Flush()
	return builder.String()
}

// WriteZincTo appends the Writer with the Grid zinc representation:
//
//	ver:"3.0" <meta>
//	<col1>, <col2>, ...
//	<row1>
//	<row2>
//	...
//
// indentSize is the number of spaces to add to each new-line.
func (grid Grid) WriteZincTo(buf *bufio.Writer, indentSize int) {
	writeIndent(buf, indentSize)
	buf.WriteString("ver:\"3.0\"")
	if !grid.meta.IsEmpty() {
		buf.WriteString(" ")
		grid.meta.WriteZincTo(buf, false)
	}
	buf.WriteString("\n")
	writeIndent(buf, indentSize)
	if len(grid.cols) == 0 { // Empty grids get just the word: empty
		buf.WriteString("empty\n")
	} else {
		for colIdx, col := range grid.cols {
			if colIdx != 0 {
				buf.WriteString(", ")
			}
			col.WriteZincTo(buf)
		}
		buf.WriteString("\n")
		writeIndent(buf, indentSize)
		for rowIdx, row := range grid.rows {
			if rowIdx != 0 {
				buf.WriteString("\n")
				writeIndent(buf, indentSize)
			}
			row.WriteZincTo(buf, grid.cols, indentSize)
		}
	}
}

// Col is a column in a Grid.
type Col struct {
	index int
	name  string
	meta  Dict
}

func newCol(index int, name string, meta Dict) Col {
	return Col{
		index: index,
		name:  name,
		meta:  meta,
	}
}

// Name returns the string name
func (col Col) Name() string {
	return col.name
}

// Meta returns the column-level metadata
func (col Col) Meta() Dict {
	return col.meta
}

// MarshalJSON represents the object as: {"name":<name>,["meta":<meta>]}
func (col Col) MarshalJSON() ([]byte, error) {
	var meta *Dict
	if !col.meta.IsEmpty() {
		meta = &col.meta
	}
	return json.Marshal(struct {
		Name string `json:"name"`
		Meta *Dict  `json:"meta,omitempty"`
	}{col.name, meta})
}

// WriteZincTo appends the Writer with the Col representation: <name> <meta>
func (col Col) WriteZincTo(buf *bufio.Writer) {
	buf.WriteString(col.name)
	if !col.meta.IsEmpty() {
		buf.WriteRune(' ')
		col.meta.WriteZincTo(buf, false)
	}
}

// Row is a row in a Grid.
type Row struct {
	items map[string]Val
}

// Get returns the Val of the given name. If the name is not found, Null is returned.
func (row Row) Get(name string) Val {
	return row.items[name]
}

// ToDict returns the values in a Dict format
func (row Row) ToDict() Dict {
	return NewDict(row.items)
}

// MarshalJSON represents the object in JSON object format: "{"<name1>":<val1>, "<name2>":<val2> ...}"
func (row Row) MarshalJSON() ([]byte, error) {
	// Use Dict.MarshalJSON to enforce alphabetical order for easier testing.
	return row.ToDict().MarshalJSON()
}

// WriteZincTo appends the Writer with the Row representation: <val1>, <val2>, ... Cols sets ordering
func (row Row) WriteZincTo(buf *bufio.Writer, cols []Col, indentSize int) {
	for colIdx, col := range cols {
		if colIdx != 0 {
			buf.WriteString(", ")
		}
		val := row.items[col.name]
		switch val := val.(type) {
		case Grid:
			indentSize = indentSize + 1
			buf.WriteString("<<\n")
			val.WriteZincTo(buf, indentSize)
			buf.WriteString("\n")
			writeIndent(buf, indentSize)
			buf.WriteString(">>")
			indentSize = indentSize - 1
		case List:
			val.WriteZincTo(buf)
		case Dict:
			val.WriteZincTo(buf, true)
		case Str:
			val.WriteZincTo(buf)
		case Uri:
			val.WriteZincTo(buf)
		default:
			buf.WriteString(val.ToZinc())
		}
	}
}

func writeIndent(buf *bufio.Writer, indentSize int) {
	for i := 0; i < indentSize; i++ {
		buf.WriteString("  ") // Each indent is 2 spaces
	}
}
