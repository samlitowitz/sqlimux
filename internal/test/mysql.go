package test

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func NewMySQLDB(t *testing.T) *sql.DB {
	dsn, err := mysqlDSNFromEnv()
	t.Log("mysql DSN: ", dsn)
	if err != nil {
		t.Fatal("mysql: dsn: ", err)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal("mysql: ", err)
	}
	t.Cleanup(func() {
		err := db.Close()
		if err != nil {
			t.Fatal("mysql: ", err)
		}
	})

	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	return db
}

func mysqlDSNFromEnv() (string, error) {
	addr := os.Getenv("MYSQL_DB_HOST")
	if len(addr) == 0 {
		return "", fmt.Errorf("no host provided")
	}
	userFile := os.Getenv("DB_USER_FILE")
	if len(userFile) == 0 {
		return "", fmt.Errorf("no user file provided")
	}
	passwordFile := os.Getenv("DB_PASSWORD_FILE")
	if len(passwordFile) == 0 {
		return "", fmt.Errorf("no password file provided")
	}
	databaseFile := os.Getenv("MYSQL_DATABASE_FILE")
	if len(databaseFile) == 0 {
		return "", fmt.Errorf("no database file provided")
	}

	user, err := os.ReadFile(userFile)
	if err != nil {
		return "", fmt.Errorf("mysql dsn from env: user: %w", err)
	}
	password, err := os.ReadFile(passwordFile)
	if err != nil {
		return "", fmt.Errorf("mysql dsn from env: password: %w", err)
	}
	database, err := os.ReadFile(databaseFile)
	if err != nil {
		return "", fmt.Errorf("mysql dsn from env: database: %w", err)
	}

	return fmt.Sprintf(
		"%s:%s@tcp(%s)/%s?multiStatements=true",
		strings.TrimSpace(string(user)),
		strings.TrimSpace(string(password)),
		addr,
		strings.TrimSpace(string(database)),
	), nil
}
