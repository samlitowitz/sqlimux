package internal_test

import (
	"context"
	_ "embed"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/samlitowitz/sqlimux/internal"
	"github.com/samlitowitz/sqlimux/internal/test"
)

//go:embed testdata/TestQueryExecutor_Execute_PostgresTypes.sql
var testQueryExecutor_Execute_PostgresTypes string

//go:embed testdata/TestQueryExecutor_Execute_SQLiteTypes.sql
var testQueryExecutor_Execute_SQLiteTypes string

func TestQueryExecutor_Execute_PostgresTypes(t *testing.T) {
	ctx := context.Background()

	// create in-memory sqlite db
	db := test.NewPostgresDB(t)

	// create table with all sqlite types
	if _, err := db.ExecContext(ctx, testQueryExecutor_Execute_PostgresTypes); err != nil {
		t.Fatal("creating table: ", err)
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
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`
	// insert one row of all null values
	nulls := []any{nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil}
	if _, err := db.ExecContext(ctx, insertStmt, nulls...); err != nil {
		t.Fatal("inserting nulls: ", err)
	}
	// insert one row of values
	now := time.Now()
	vals := []any{
		1, 2, 3, 4.1,

		"char",
		"varchar",
		"text",

		[]byte{0x0, 0x1, 0x2, 0x3},

		now,
		now,
		now,

		true,
	}
	if _, err := db.ExecContext(ctx, insertStmt, vals...); err != nil {
		t.Fatal("inserting nulls: ", err)
	}

	expected := [][]string{
		{"", "", "", "", "", "", "", "", "", "", ""},
		{"1", "3.141", "text", "blob"},
	}

	// execute select query
	executor := internal.NewQueryExecutor(db)

	actual, err := executor.Execute(ctx, `SELECT * FROM "column_type_test"`)
	if err != nil {
		t.Fatal("query executor: ", err)
	}

	// assert correct values
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Fatal(test.Mismatch("query executor: results: ", diff))
	}
}

func TestQueryExecutor_Execute_SQLiteTypes(t *testing.T) {
	ctx := context.Background()

	// create in-memory sqlite db
	db := test.NewSQLiteDB(t, ":memory:")

	// create table with all sqlite types
	if _, err := db.ExecContext(ctx, testQueryExecutor_Execute_SQLiteTypes); err != nil {
		t.Fatal("creating table: ", err)
	}

	insertStmt := `
INSERT INTO "column_type_test" ("integer_col", "real_col", "text_col", "blob_col")
VALUES (?, ?, ?, ?)
`
	// insert one row of all null values
	if _, err := db.ExecContext(ctx, insertStmt, nil, nil, nil, nil); err != nil {
		t.Fatal("inserting nulls: ", err)
	}
	// insert one row of values
	if _, err := db.ExecContext(ctx, insertStmt, 1, 3.141, "text", "blob"); err != nil {
		t.Fatal("inserting nulls: ", err)
	}

	expected := [][]string{
		{"", "", "", ""},
		{"1", "3.141", "text", "blob"},
	}

	// execute select query
	executor := internal.NewQueryExecutor(db)

	actual, err := executor.Execute(ctx, `SELECT * FROM "column_type_test"`)
	if err != nil {
		t.Fatal("query executor: ", err)
	}

	// assert correct values
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Fatal(test.Mismatch("query executor: results: ", diff))
	}
}
