package parser

type ColumnType int

const (
	ColumnTypeLink ColumnType = iota
	ColumnTypeStart
	ColumnTypeEnd
)

type Column struct {
	Title string
	Type  ColumnType
}

func Parse(contents string) ([]ColumnType, error) {
	return nil, nil
}
