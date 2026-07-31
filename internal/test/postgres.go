package test

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func NewPostgresDB(t *testing.T) *sql.DB {
	dburl, err := postgresDSNFromEnv()
	if err != nil {
		t.Fatal("pgsql: dburl: ", err)
	}
	db, err := sql.Open("pgx", dburl)
	if err != nil {
		t.Fatal("pgsql: ", err)
	}
	t.Cleanup(func() {
		err := db.Close()
		if err != nil {
			t.Fatal("pgsql: ", err)
		}
	})
	return db
}

func postgresDSNFromEnv() (string, error) {
	host := os.Getenv("POSTGRES_DB_HOST")
	if len(host) == 0 {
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

	user, err := os.ReadFile(userFile)
	if err != nil {
		return "", fmt.Errorf("pgsql dburl from env: user: %w", err)
	}
	password, err := os.ReadFile(passwordFile)
	if err != nil {
		return "", fmt.Errorf("pgsql dburl from env: password: %w", err)
	}
	dbURL := fmt.Sprintf(
		"postgres://%s:%s@%s/%s",
		strings.TrimSpace(string(user)),
		strings.TrimSpace(string(password)),
		host,
		strings.TrimSpace(string(user)),
	)

	connConfig, err := pgx.ParseConfig(dbURL)
	if err != nil {
		return "", fmt.Errorf("parse config: %w", err)
	}
	//devLogger, err := zap.NewDevelopment()
	//if err != nil {
	//	return "", fmt.Errorf("new dev logger: %w", err)
	//}
	//connConfig.Tracer = &tracelog.TraceLog{
	//	Logger:   pgx_zap.NewLogger(devLogger),
	//	LogLevel: tracelog.LogLevelError,
	//}
	connStr := stdlib.RegisterConnConfig(connConfig)
	return connStr, nil
}
