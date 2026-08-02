package internal

import (
	"context"
	"database/sql"
	"fmt"
)

type QueryExecutor struct {
	db  *sql.DB
	out chan []string
}

func NewQueryExecutor(db *sql.DB) *QueryExecutor {
	return &QueryExecutor{
		db:  db,
		out: make(chan []string),
	}
}

func (qe *QueryExecutor) Out() <-chan []string {
	return qe.out
}

func (qe *QueryExecutor) Reset() <-chan []string {
	qe.out = make(chan []string)
	return qe.out
}

func (qe *QueryExecutor) Execute(ctx context.Context, query string) error {
	defer close(qe.out)
	rows, err := qe.db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed retrieving rows: %w", err)
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return fmt.Errorf("failed retrieving column types: %w", err)
	}

	values := make([]sql.RawBytes, len(colTypes))
	scanArgs := make([]any, len(colTypes))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	for rows.Next() {
		err = rows.Scan(scanArgs...)
		if err != nil {
			return fmt.Errorf("failed scanning row: %w", err)
		}
		// no sync.Pool for now, ergonomics feel off, measure first
		rowResult := make([]string, len(colTypes))
		for i, colBytes := range values {
			if colBytes == nil {
				rowResult[i] = ""
				continue
			}
			rowResult[i] = string(colBytes)
		}
		qe.out <- rowResult
	}
	return nil
}
