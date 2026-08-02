package internal_test

import (
	"context"
	_ "embed"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/samlitowitz/sqlimux/internal"
	"github.com/samlitowitz/sqlimux/internal/test"
)

const (
	shortRFC3339Nano = "2006-01-02T15:04:05.999999Z07:00"
)

//go:embed testdata/TestQueryExecutor_Execute_MySQLTypes.sql
var testQueryExecutor_Execute_MySQLTypes string

//go:embed testdata/TestQueryExecutor_Execute_PostgresTypes.sql
var testQueryExecutor_Execute_PostgresTypes string

//go:embed testdata/TestQueryExecutor_Execute_SQLiteTypes.sql
var testQueryExecutor_Execute_SQLiteTypes string

func TestQueryExecutor_Execute_MySQLTypes(t *testing.T) {
	ctx := context.Background()

	db := test.NewMySQLDB(t)

	// create table with all sqlite types
	if _, err := db.ExecContext(ctx, testQueryExecutor_Execute_MySQLTypes); err != nil {
		t.Fatal("creating table: ", err)
	}

	insertStmt := `
INSERT INTO column_type_test (
	col_tinyint,
	col_smallint,
	col_mediumint,
	col_int,
	col_bigint,
	col_decimal,
	col_float,
	col_double,
	col_bit,

	col_date,
	col_time,
	col_datetime,
	col_timestamp,
	col_year,

	col_char,
	col_varchar,
	col_tinytext,
	col_text,
	col_mediumtext,
	col_longtext,

	col_binary,
	col_varbinary,
	col_tinyblob,
	col_blob,
	col_mediumblob,
	col_longblob,

	col_json,
	col_enum,
	col_set
)
VALUES (
	?, ?, ?, ?, ?, ?, ?, ?, ?,
	?, ?, ? ,?, ?,
	?, ?, ?, ?, ?, ?,
	?, ?, ?, ?, ?, ?,
	?, ?, ?
)
`
	// insert one row of all null values
	nulls := []any{
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil,
		nil, nil, nil,
	}
	if _, err := db.ExecContext(ctx, insertStmt, nulls...); err != nil {
		t.Fatal("inserting nulls: ", err)
	}
	// insert one row of values
	now := time.Now()
	vals := []any{
		1, 2, 3, 4, 5, 6.1, 7.1, 8.1, []byte{0x01},

		now, now, now, now, now.Year(),

		"char",
		"varchar",
		"tinytext",
		"text",
		"mediumtext",
		"longtext",

		[]byte{0x0, 0x0, 0x0},
		[]byte{0x1, 0x0, 0x0},
		[]byte{0x0, 0x1, 0x0},
		[]byte{0x1, 0x1, 0x0},
		[]byte{0x0, 0x0, 0x1},
		[]byte{0x1, 0x0, 0x1},

		`{"a": 0, "b": "b"}`,
		"value1",
		"a",
	}
	if _, err := db.ExecContext(ctx, insertStmt, vals...); err != nil {
		t.Fatal("inserting values: ", err)
	}

	expected := [][]string{
		{
			"", "", "", "", "", "", "", "", "",
			"", "", "", "", "",
			"", "", "", "", "", "",
			"", "", "", "", "", "",
			"", "", "",
		},
		{
			"1", "2", "3", "4", "5", "6.10", "7.1", "8.1", string([]byte{0x01}),

			now.Format(time.DateOnly), now.Format(time.TimeOnly), now.Format(time.DateTime), now.Format(time.DateTime), now.Format("2006"),

			"char",
			"varchar",
			"tinytext",
			"text",
			"mediumtext",
			"longtext",

			string([]byte{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0}),
			string([]byte{0x1, 0x0, 0x0}),
			string([]byte{0x0, 0x1, 0x0}),
			string([]byte{0x1, 0x1, 0x0}),
			string([]byte{0x0, 0x0, 0x1}),
			string([]byte{0x1, 0x0, 0x1}),

			`{"a": 0, "b": "b"}`,
			"value1",
			"a",
		},
	}

	// execute select query
	executor := internal.NewQueryExecutor(db)

	var wg sync.WaitGroup
	var actual [][]string

	wg.Add(1)

	go func(in <-chan []string, results *[][]string) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case result, ok := <-in:
				if !ok {
					return
				}
				*results = append(*results, result)
			default:
			}
		}
	}(executor.Out(), &actual)

	err := executor.Execute(ctx, `SELECT * FROM column_type_test`)
	if err != nil {
		t.Fatal("query executor: ", err)
	}

	// assert correct values
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Fatal(test.Mismatch("query executor: results: ", diff))
	}
}

func TestQueryExecutor_Execute_PostgresTypes(t *testing.T) {
	ctx := context.Background()

	db := test.NewPostgresDB(t)

	// create table with all sqlite types
	if _, err := db.ExecContext(ctx, testQueryExecutor_Execute_PostgresTypes); err != nil {
		t.Fatal("postgres: creating table: ", err)
	}

	insertStmt := `
INSERT INTO "column_type_test" (
	"smallint_col",
	"integer_col",
	"bigint_col",
	"numeric_col",

	"char_col",
	"varchar_col",
	"text_col",

	"bytea_col",

	"date_col",
	"timestamp_col",
	"timestamptz_col",

	"boolean_col"
)
VALUES (
	$1, $2, $3, $4,
	$5, $6, $7,
	$8,
	$9, $10, $11,
	$12
)
`
	// insert one row of all null values
	nulls := []any{
		nil, nil, nil, nil,
		nil, nil, nil,
		nil,
		nil, nil, nil,
		nil,
	}
	_ = nulls
	if _, err := db.ExecContext(ctx, insertStmt, nulls...); err != nil {
		//if _, err := db.ExecContext(ctx, insertStmt); err != nil {
		t.Fatal("postgres: inserting nulls: ", err)
	}
	// insert one row of values
	now := time.Now().In(time.UTC)
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	vals := []any{
		1, 2, 3, 4.1,

		"char", "varchar", "text",

		[]byte{0x0, 0x1, 0x2, 0x3},

		now, now, now,

		true,
	}
	if _, err := db.ExecContext(ctx, insertStmt, vals...); err != nil {
		t.Fatal("postgres: inserting values: ", err)
	}

	expected := [][]string{
		{
			"", "", "", "",
			"", "", "",
			"",
			"", "", "",
			"",
		},
		{
			"1", "2", "3", "4.10",
			"char      ", "varchar", "text",
			string([]byte{0x0, 0x1, 0x2, 0x3}),
			nowDate.Format(time.RFC3339), now.Format(shortRFC3339Nano), now.Format(shortRFC3339Nano),
			"true",
		},
	}

	// execute select query
	executor := internal.NewQueryExecutor(db)

	var wg sync.WaitGroup
	var actual [][]string

	wg.Add(1)

	go func(in <-chan []string, results *[][]string) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case result, ok := <-in:
				if !ok {
					return
				}
				*results = append(*results, result)
			default:
			}
		}
	}(executor.Out(), &actual)

	err := executor.Execute(ctx, `SELECT * FROM "column_type_test"`)
	if err != nil {
		t.Fatal("postgres: query executor: ", err)
	}

	// assert correct values
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Fatal(test.Mismatch("postgres: query executor: results: ", diff))
	}
}

func TestQueryExecutor_Execute_SQLiteTypes(t *testing.T) {
	ctx := context.Background()

	// create in-memory sqlite db
	db := test.NewSQLiteDB(t, ":memory:")

	// create table with all sqlite types
	if _, err := db.ExecContext(ctx, testQueryExecutor_Execute_SQLiteTypes); err != nil {
		t.Fatal("sqlite: creating table: ", err)
	}

	insertStmt := `
INSERT INTO "column_type_test" ("integer_col", "real_col", "text_col", "blob_col")
VALUES (?, ?, ?, ?)
`
	// insert one row of all null values
	if _, err := db.ExecContext(ctx, insertStmt, nil, nil, nil, nil); err != nil {
		t.Fatal("sqlite: inserting nulls: ", err)
	}
	// insert one row of values
	if _, err := db.ExecContext(ctx, insertStmt, 1, 3.141, "text", "blob"); err != nil {
		t.Fatal("sqlite: inserting values: ", err)
	}

	expected := [][]string{
		{"", "", "", ""},
		{"1", "3.141", "text", "blob"},
	}

	// execute select query
	executor := internal.NewQueryExecutor(db)

	var wg sync.WaitGroup
	var actual [][]string

	wg.Add(1)

	go func(in <-chan []string, results *[][]string) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case result, ok := <-in:
				if !ok {
					return
				}
				*results = append(*results, result)
			default:
			}
		}
	}(executor.Out(), &actual)

	err := executor.Execute(ctx, `SELECT * FROM "column_type_test"`)
	if err != nil {
		t.Fatal("sqlite: query executor: ", err)
	}

	wg.Wait()

	// assert correct values
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Fatal(test.Mismatch("sqlite: query executor: results: ", diff))
	}
}
