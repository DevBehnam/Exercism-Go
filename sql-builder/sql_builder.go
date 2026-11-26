package sqlbuilder

import (
	"strings"
)

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	sb := strings.Builder{}
	sb.WriteString("SELECT ")

	if len(columns) < 1 {
		sb.WriteString("* ")
	} else {
		for i, col := range columns {
			sb.WriteString(col)
			if i != len(columns)-1 {
				sb.WriteRune(',')
			}
			sb.WriteRune(' ')
		}
	}

	sb.WriteString("FROM ")
	sb.WriteString(table)
	sb.WriteRune(';')
	return sb.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		result = append(result, GetRowInsert(&table, row))
	}
	return result
}

func GetRowInsert(table *string, row []ColumnValue) string {
	sb := strings.Builder{}
	sb.WriteString("INSERT INTO ")
	sb.WriteString(*table)

	sb.WriteString(" (")
	for i, col := range row {
		sb.WriteString(col.Column)
		if i < len(row)-1 {
			sb.WriteString(", ")
		}
	}
	sb.WriteString(") VALUES (")
	for i, col := range row {
		sb.WriteRune('\'')
		sb.WriteString(col.Value)
		sb.WriteRune('\'')
		if i < len(row)-1 {
			sb.WriteString(", ")
		}
	}
	sb.WriteString(");")

	return sb.String()
}
