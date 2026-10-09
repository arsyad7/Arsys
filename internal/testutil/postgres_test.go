package testutil

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

// TestPostgresPgvector intentionally fails when the dedicated test URL is absent;
// it must not silently pass with a mock or connect to an application database.
func TestPostgresPgvector(t *testing.T) {
	raw := os.Getenv("ARSYS_F0_TEST_DATABASE_URL")
	if raw == "" {
		t.Fatal("BLOCKED: set ARSYS_F0_TEST_DATABASE_URL to the dedicated arsys_f0_* database from compose.f0.yaml")
	}
	ctx := context.Background()
	cfg, err := parseF0DatabaseURL(raw)
	if err != nil {
		t.Fatalf("refusing unsafe F0 database target: %v", err)
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("connect dedicated test database: %v", err)
	}
	defer conn.Close(ctx)
	var version, extension string
	if _, err := conn.Exec(ctx, "create extension if not exists vector"); err != nil {
		t.Fatalf("create vector extension: %v", err)
	}
	if err := conn.QueryRow(ctx, "select current_setting('server_version'), extversion from pg_extension where extname = 'vector'").Scan(&version, &extension); err != nil {
		t.Fatalf("pgvector extension missing or unavailable: %v", err)
	}
	var distance float64
	if err := conn.QueryRow(ctx, "select '[1,2,3]'::vector <=> '[1,2,3]'::vector").Scan(&distance); err != nil {
		t.Fatalf("real vector operator failed: %v", err)
	}
	if distance != 0 {
		t.Fatalf("expected identical vector distance 0, got %v", distance)
	}
	t.Logf("database=%s postgres=%s pgvector=%s vector_operator=PASS", cfg.Database, version, extension)
}

const expectedF0DatabaseURL = "postgres://arsys_f0:arsys_f0_local_only@127.0.0.1:55440/arsys_f0_test?sslmode=disable"

// parseF0DatabaseURL validates the effective pgx target before any connection or DDL.
func parseF0DatabaseURL(raw string) (*pgx.ConnConfig, error) {
	cfg, err := pgx.ParseConfig(raw)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	if cfg.Host != "127.0.0.1" || cfg.Port != 55440 || cfg.User != "arsys_f0" || cfg.Password != "arsys_f0_local_only" {
		return nil, ErrUnsafeEndpoint
	}
	if cfg.Database != "arsys_f0_test" {
		return nil, ErrUnsafeDatabase
	}
	return cfg, nil
}

func TestF0DatabaseURLRejectsUnsafeTargets(t *testing.T) {
	tests := []struct {
		name, url string
	}{{
		name: "remote host", url: "postgres://arsys_f0:arsys_f0_local_only@db.example.test:55440/arsys_f0_test?sslmode=disable",
	}, {
		name: "private network host", url: "postgres://arsys_f0:arsys_f0_local_only@10.1.2.3:55440/arsys_f0_test?sslmode=disable",
	}, {
		name: "localhost alias", url: "postgres://arsys_f0:arsys_f0_local_only@localhost:55440/arsys_f0_test?sslmode=disable",
	}, {
		name: "wrong port", url: "postgres://arsys_f0:arsys_f0_local_only@127.0.0.1:5432/arsys_f0_test?sslmode=disable",
	}, {
		name: "wrong test database", url: "postgres://arsys_f0:arsys_f0_local_only@127.0.0.1:55440/arsys_f0_other?sslmode=disable",
	}, {
		name: "wrong role", url: "postgres://other:arsys_f0_local_only@127.0.0.1:55440/arsys_f0_test?sslmode=disable",
	}, {
		name: "wrong password", url: "postgres://arsys_f0:other@127.0.0.1:55440/arsys_f0_test?sslmode=disable",
	}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseF0DatabaseURL(test.url); err == nil {
				t.Fatal("unsafe database target was accepted")
			}
		})
	}
}

func TestF0DatabaseURLAcceptsOnlyDedicatedLoopbackTarget(t *testing.T) {
	cfg, err := parseF0DatabaseURL(expectedF0DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "127.0.0.1" || cfg.Port != 55440 || cfg.Database != "arsys_f0_test" || cfg.User != "arsys_f0" {
		t.Fatalf("unexpected parsed target: host=%s port=%d database=%s user=%s", cfg.Host, cfg.Port, cfg.Database, cfg.User)
	}
}
