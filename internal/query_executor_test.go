package internal_test

import (
	"context"
	_ "embed"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/samlitowitz/sqlimux/internal"
	"github.com/samlitowitz/sqlimux/internal/test"
)

//go:embed testdata/TestQueryExecutor_Execute_SQLiteTypes.sql
var testQueryExecutor_Execute_SQLiteTypes string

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
