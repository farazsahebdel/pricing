package repository

import (
	"context"
	"testing"
)

func TestNewPostgresRepoInvalidDSN(t *testing.T) {
	_, err := NewPostgresRepo(context.Background(), "not-a-valid-dsn")
	if err == nil {
		t.Fatal("expected error for invalid DSN")
	}
}

func TestNewPostgresRepoEmptyDSN(t *testing.T) {
	_, err := NewPostgresRepo(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty DSN")
	}
}

func TestMigrateEmbeddedSQL(t *testing.T) {
	if createTickersSQL == "" {
		t.Fatal("embedded migration SQL is empty")
	}
	if len(createTickersSQL) < 50 {
		t.Fatal("embedded migration SQL seems too short")
	}
}

func TestRepositoryInterface(t *testing.T) {
	var _ Repository = (*PostgresRepo)(nil)
}
