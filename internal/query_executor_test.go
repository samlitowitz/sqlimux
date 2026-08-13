package internal_test

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/csv"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/samlitowitz/sqlimux/internal"
	targetsPkg "github.com/samlitowitz/sqlimux/internal/targets"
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
	mysqlDSN, err := test.MySQLDSNFromEnv()
	if err != nil {
		t.Fatal("mysql: dsn: ", err)
	}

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
	now = time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, now.Location())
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

	_ = db.Close()

	expected := [][]string{
		{
			"col_tinyint", "col_smallint", "col_mediumint", "col_int", "col_bigint", "col_decimal", "col_float", "col_double", "col_bit",
			"col_date", "col_time", "col_datetime", "col_timestamp", "col_year",
			"col_char", "col_varchar", "col_tinytext", "col_text", "col_mediumtext", "col_longtext",
			"col_binary", "col_varbinary", "col_tinyblob", "col_blob", "col_mediumblob", "col_longblob",
			"col_json", "col_enum", "col_set",
		},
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
	targets := targetsPkg.Targets{
		Targets: []targetsPkg.Target{
			{
				TargetID: "mysqlTest1",
				Type:     targetsPkg.MySQL,
				DSN:      mysqlDSN,
			},
		},
	}

	var buf bytes.Buffer

	executor := internal.NewQueryExecutor(targets)
	err = executor.Execute(ctx, `SELECT * FROM column_type_test`, &buf)
	if err != nil {
		t.Fatal("mysql: query executor: ", err)
	}

	csvR := csv.NewReader(&buf)
	actual, err := csvR.ReadAll()
	if err != nil {
		t.Fatal("mysql: csv read failure: ", err)
	}

	// assert correct values
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Fatal(test.Mismatch("query executor: results: ", diff))
	}
}

func TestQueryExecutor_Execute_PostgresTypes(t *testing.T) {
	postgresDSN, err := test.PostgresDSNFromEnv()
	if err != nil {
		t.Fatal("pgsql: dsn: ", err)
	}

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
	now = time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, now.Location())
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

	_ = db.Close()

	expected := [][]string{
		{
			"smallint_col", "integer_col", "bigint_col", "numeric_col",
			"char_col", "varchar_col", "text_col",
			"bytea_col",
			"date_col", "timestamp_col", "timestamptz_col",
			"boolean_col",
		},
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
	targets := targetsPkg.Targets{
		Targets: []targetsPkg.Target{
			{
				TargetID: "postgresTest1",
				Type:     targetsPkg.Postgres,
				DSN:      postgresDSN,
			},
		},
	}

	var buf bytes.Buffer

	executor := internal.NewQueryExecutor(targets)
	err = executor.Execute(ctx, `SELECT * FROM "column_type_test"`, &buf)
	if err != nil {
		t.Fatal("postgres: query executor: ", err)
	}

	csvR := csv.NewReader(&buf)
	actual, err := csvR.ReadAll()
	if err != nil {
		t.Fatal("postgres: csv read failure: ", err)
	}

	// assert correct values
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Fatal(test.Mismatch("postgres: query executor: results: ", diff))
	}
}

func TestQueryExecutor_Execute_SQLiteTypes(t *testing.T) {
	// REFURL: https://github.com/golang/go/blob/988b718f4130ab5b3ce5a5774e1a58e83c92a163/src/path/filepath/path_test.go#L600
	// -- START -- //
	if runtime.GOOS == "ios" {
		restore := test.Chtmpdir(t)
		defer restore()
	}

	tmpDir := t.TempDir()

	sqliteDSN := "file:" + tmpDir + string(os.PathSeparator) + "sqlite_test.db"

	ctx := context.Background()

	// create in-memory sqlite db
	db := test.NewSQLiteDB(t, sqliteDSN)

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

	_ = db.Close()

	expected := [][]string{
		{"integer_col", "real_col", "text_col", "blob_col"},
		{"", "", "", ""},
		{"1", "3.141", "text", "blob"},
	}

	// execute select query
	targets := targetsPkg.Targets{
		Targets: []targetsPkg.Target{
			{
				TargetID: "sqliteTest1",
				Type:     targetsPkg.SQLite,
				DSN:      sqliteDSN,
			},
		},
	}

	var buf bytes.Buffer

	executor := internal.NewQueryExecutor(targets)
	err := executor.Execute(ctx, `SELECT * FROM "column_type_test"`, &buf)
	if err != nil {
		t.Fatal("sqlite: query executor: ", err)
	}

	csvR := csv.NewReader(&buf)
	actual, err := csvR.ReadAll()
	if err != nil {
		t.Fatal("sqlite: csv read failure: ", err)
	}

	// assert correct values
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Fatal(test.Mismatch("sqlite: query executor: results: ", diff))
	}
}

func TestQueryExecutor_Execute_MultipleSQLiteTypes(t *testing.T) {
	// REFURL: https://github.com/golang/go/blob/988b718f4130ab5b3ce5a5774e1a58e83c92a163/src/path/filepath/path_test.go#L600
	// -- START -- //
	if runtime.GOOS == "ios" {
		restore := test.Chtmpdir(t)
		defer restore()
	}

	tmpDir := t.TempDir()

	ctx := context.Background()

	targets := targetsPkg.Targets{
		Targets: []targetsPkg.Target{},
	}
	expected := [][]string{
		{"integer_col", "real_col", "text_col", "blob_col"},
	}

	for i := 0; i < 4; i++ {
		sqliteDSN := "file:" + tmpDir + string(os.PathSeparator) + fmt.Sprintf("sqlite_test_%d.db", i)

		// create in-memory sqlite db
		db := test.NewSQLiteDB(t, sqliteDSN)

		// create table with all sqlite types
		if _, err := db.ExecContext(ctx, testQueryExecutor_Execute_SQLiteTypes); err != nil {
			t.Fatal("sqlite: creating table: ", err)
		}

		insertStmt := `
INSERT INTO "column_type_test" ("integer_col", "real_col", "text_col", "blob_col")
VALUES (?, ?, ?, ?)
`
		args := []any{i, float64(i) + 0.141, fmt.Sprintf("text:%d", i), fmt.Sprintf("blob:%d", i)}

		// insert one row of values
		if _, err := db.ExecContext(ctx, insertStmt, args...); err != nil {
			t.Fatal("sqlite: inserting values: ", err)
		}

		_ = db.Close()

		targets.Targets = append(targets.Targets, targetsPkg.Target{TargetID: fmt.Sprintf("sqliteTest%d", i), Type: targetsPkg.SQLite, DSN: sqliteDSN})
		expected = append(expected, []string{fmt.Sprintf("%d", args[0]), fmt.Sprintf("%.3f", args[1]), fmt.Sprintf("%s", args[2]), fmt.Sprintf("%s", args[3])})
	}
	var buf bytes.Buffer

	executor := internal.NewQueryExecutor(targets)
	err := executor.Execute(ctx, `SELECT * FROM "column_type_test"`, &buf)
	if err != nil {
		t.Fatal("sqlite: query executor: ", err)
	}

	csvR := csv.NewReader(&buf)
	actual, err := csvR.ReadAll()
	if err != nil {
		t.Fatal("sqlite: csv read failure: ", err)
	}

	// assert correct values
	if diff := cmp.Diff(expected, actual, cmpopts.SortSlices(lessStringsFn), cmpopts.SortSlices(lessStringSliceFn)); diff != "" {
		t.Fatal(test.Mismatch("sqlite: query executor: results: ", diff))
	}
}

func lessStringsFn(a, b string) bool {
	return a < b
}

func lessStringSliceFn(a, b []string) bool {
	return strings.Join(a, ",") < strings.Join(b, ",")
}
