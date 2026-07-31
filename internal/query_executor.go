package internal

import (
	"context"
	"database/sql"
	"fmt"
)

type QueryExecutor struct {
	db *sql.DB
}

func NewQueryExecutor(db *sql.DB) *QueryExecutor {
	return &QueryExecutor{
		db,
	}
}

func (qe *QueryExecutor) Execute(ctx context.Context, query string) ([][]string, error) {
	rows, err := qe.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed retrieving rows: %w", err)
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("failed retrieving column types: %w", err)
	}

	values := make([]sql.RawBytes, len(colTypes))
	scanArgs := make([]any, len(colTypes))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	var results [][]string
	for rows.Next() {
		err = rows.Scan(scanArgs...)
		if err != nil {
			return nil, fmt.Errorf("failed scanning row: %w", err)
		}
		rowResult := make([]string, len(colTypes))
		for i, colBytes := range values {
			if colBytes == nil {
				rowResult[i] = ""
				continue
			}
			rowResult[i] = string(colBytes)
		}
		results = append(results, rowResult)
	}

	return results, nil
}
