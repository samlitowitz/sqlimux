package test

import (
	"database/sql"
	"os"
	"testing"

	_ "modernc.org/sqlite"
)

func NewSQLiteDB(t *testing.T, dsn string) *sql.DB {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal("sqlite: new: ", err)
	}
	t.Cleanup(func() {
		err := db.Close()
		if err != nil {
			t.Fatal("sqlite: close: ", err)
		}
	})
	return db
}

func SQLiteExecSQLFile(db *sql.DB, file string) error {
	code, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	stmt, err := db.Prepare(string(code))
	if err != nil {
		return err
	}
	defer func(stmt *sql.Stmt) {
		_ = stmt.Close()
	}(stmt)
	_, err = stmt.Exec()
	if err != nil {
		return err
	}
	return nil
}
