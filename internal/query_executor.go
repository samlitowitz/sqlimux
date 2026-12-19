package internal

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"sync"

	targetsPkg "github.com/samlitowitz/sqlimux/internal/targets"
	"golang.org/x/sync/errgroup"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

type TargetError struct {
	Target targetsPkg.Target
	Err    error
}

func (err TargetError) Error() string {
	return fmt.Sprintf("target: %s: %s", err.Target.TargetID, err.Err)
}

type QueryExecutor struct {
	haltOnFailure bool
	targets       targetsPkg.Targets
}

func NewQueryExecutor(targets targetsPkg.Targets, opts ...Option) *QueryExecutor {
	options := options{}
	for _, opt := range opts {
		opt.apply(&options)
	}
	return &QueryExecutor{
		options.haltOnFailure,
		targets,
	}
}

func (qe *QueryExecutor) Execute(parentCtx context.Context, query string, w io.Writer) error {
	childCtx, childCancel := context.WithCancel(parentCtx)
	defer childCancel()

	var headerOnce sync.Once
	headerChan := make(chan []string)
	recordsChan := make(chan []string, len(qe.targets.Targets))

	errChan := make(chan error)
	var allErrors []error

	if !qe.haltOnFailure {
		go func() {
			for {
				select {
				case err, ok := <-errChan:
					if !ok {
						return
					}
					allErrors = append(allErrors, err)
				default:
				}
			}
		}()
	}

	g, gCtx := errgroup.WithContext(childCtx)

	for _, target := range qe.targets.Targets {
		target := target
		g.Go(func() error {
			err := executeOnTarget(gCtx, &headerOnce, qe.targets.IncludeTargetID, target, query, headerChan, recordsChan)
			if err != nil {
				if qe.haltOnFailure {
					return &TargetError{Target: target, Err: err}
				}
				errChan <- &TargetError{Target: target, Err: err}
				return nil
			}
			return nil
		})
	}

	go func() {
		_ = g.Wait()
		close(headerChan)
		close(recordsChan)
	}()

	csvW := csv.NewWriter(w)
	defer csvW.Flush()

	if header, ok := <-headerChan; ok {
		if err := csvW.Write(header); err != nil {
			return fmt.Errorf("write header failure: %w", err)
		}
	}

	var csvWriteErr error

	for record := range recordsChan {
		if err := csvW.Write(record); err != nil {
			csvWriteErr = fmt.Errorf("write record failure: %w", err)
			childCancel()
			break
		}
	}
	csvW.Flush()

	if csvWriteErr == nil {
		if err := csvW.Error(); err != nil {
			csvWriteErr = fmt.Errorf("flush csv failure: %w", err)
		}
	}

	groupErr := g.Wait()

	if csvWriteErr != nil {
		return csvWriteErr
	}

	return groupErr
}

func executeOnTarget(
	ctx context.Context,
	headerOnce *sync.Once,
	includeTargetID bool,
	target targetsPkg.Target,
	query string,
	headerChan chan<- []string,
	recordsChan chan<- []string,
) error {
	var db *sql.DB
	var err error
	switch target.Type {
	case targetsPkg.MySQL:
		db, err = sql.Open("mysql", target.DSN)
		if err != nil {
			return err
		}
	case targetsPkg.Postgres:
		db, err = sql.Open("pgx", target.DSN)
		if err != nil {
			return err
		}
	case targetsPkg.SQLite:
		db, err = sql.Open("sqlite", target.DSN)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported target type: %s", target.Type)
	}

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed retrieving rows: %w", err)
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return fmt.Errorf("failed retrieving column types: %w", err)
	}

	// number of columns we write, different than number of columns we scan
	// because if `includeTargetID` then we add a column of our own to the output
	// which is not from the DB
	outColsCount := len(colTypes)
	if includeTargetID {
		outColsCount += 1
	}

	if err = ctx.Err(); err != nil {
		return err
	}

	headerOnce.Do(func() {
		colHeaders := make([]string, 0, outColsCount)
		if includeTargetID {
			colHeaders = append(colHeaders, "targetID")
		}
		for _, colType := range colTypes {
			colHeaders = append(colHeaders, colType.Name())
		}
		headerChan <- colHeaders
	})

	valColsCount := len(colTypes)
	values := make([]sql.RawBytes, valColsCount)
	scanArgs := make([]any, valColsCount)
	for i := range values {
		scanArgs[i] = &values[i]
	}

	for rows.Next() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			err = rows.Scan(scanArgs...)
			if err != nil {
				return fmt.Errorf("failed scanning row: %w", err)
			}
			rowResult := make([]string, 0, outColsCount)
			if includeTargetID {
				rowResult = append(rowResult, target.TargetID)
			}
			for _, colBytes := range values {
				if colBytes == nil {
					rowResult = append(rowResult, "")
					continue
				}
				rowResult = append(rowResult, string(colBytes))
			}
			recordsChan <- rowResult
		}
	}
	return nil
}
