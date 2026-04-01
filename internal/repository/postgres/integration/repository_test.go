//go:build integration

package integration

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
	"github.com/Koval-Dmitrii/links-shortener/internal/repository/postgres"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func getTestDSN(t *testing.T) string {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/links_shortener_test?sslmode=disable"
	}
	return dsn
}

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := getTestDSN(t)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Skipf("postgres not available: %v", err)
	}

	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS links (
			code VARCHAR(10) PRIMARY KEY,
			original_url TEXT NOT NULL UNIQUE
		)
	`)
	if err != nil {
		db.Close()
		t.Fatalf("failed to create table: %v", err)
	}

	_, err = db.ExecContext(ctx, "TRUNCATE TABLE links")
	if err != nil {
		db.Close()
		t.Fatalf("failed to truncate table: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

func TestPostgresRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewPostgresRepository(db)
	ctx := context.Background()

	tests := []struct {
		name    string
		code    string
		url     string
		wantErr error
		setup   func()
	}{
		{
			name:    "create new link",
			code:    "abc123test",
			url:     "https://example.com",
			wantErr: nil,
		},
		{
			name:    "duplicate code returns error",
			code:    "duplicate_",
			url:     "https://example.com/unique1",
			wantErr: nil,
			setup: func() {
				_ = repo.Create(ctx, "duplicate_", "https://example.com/unique1")
			},
		},
		{
			name:    "duplicate url returns existing code",
			code:    "newcode___",
			url:     "https://example.com/dup",
			wantErr: apperrors.ErrOriginalExists,
			setup: func() {
				_ = repo.Create(ctx, "existcode_", "https://example.com/dup")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _ = db.ExecContext(ctx, "TRUNCATE TABLE links")

			if tt.setup != nil {
				tt.setup()
			}

			err := repo.Create(ctx, tt.code, tt.url)
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Errorf("Create() unexpected error = %v", err)
			}
		})
	}
}

func TestPostgresRepository_GetByCode(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewPostgresRepository(db)
	ctx := context.Background()

	testCode := "testcode__"
	testURL := "https://example.com/test"
	if err := repo.Create(ctx, testCode, testURL); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	tests := []struct {
		name    string
		code    string
		want    string
		wantErr error
	}{
		{
			name:    "existing code",
			code:    testCode,
			want:    testURL,
			wantErr: nil,
		},
		{
			name:    "non-existing code",
			code:    "notfound__",
			want:    "",
			wantErr: apperrors.ErrLinkNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByCode(ctx, tt.code)
			if err != tt.wantErr {
				t.Errorf("GetByCode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GetByCode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPostgresRepository_GetByOriginal(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewPostgresRepository(db)
	ctx := context.Background()

	testCode := "origtest__"
	testURL := "https://example.com/original"
	if err := repo.Create(ctx, testCode, testURL); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	tests := []struct {
		name    string
		url     string
		want    string
		wantErr error
	}{
		{
			name:    "existing url",
			url:     testURL,
			want:    testCode,
			wantErr: nil,
		},
		{
			name:    "non-existing url",
			url:     "https://notfound.com",
			want:    "",
			wantErr: apperrors.ErrLinkNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByOriginal(ctx, tt.url)
			if err != tt.wantErr {
				t.Errorf("GetByOriginal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("GetByOriginal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPostgresRepository_ConcurrentInsert(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewPostgresRepository(db)
	ctx := context.Background()

	testURL := "https://example.com/concurrent"
	codes := []string{"conc_code1", "conc_code2", "conc_code3"}

	results := make(chan error, len(codes))

	for _, code := range codes {
		go func(c string) {
			results <- repo.Create(ctx, c, testURL)
		}(code)
	}

	var successCount, existsCount int
	for range codes {
		err := <-results
		if err == nil {
			successCount++
		} else if err == apperrors.ErrOriginalExists {
			existsCount++
		} else {
			t.Errorf("unexpected error: %v", err)
		}
	}

	if successCount != 1 {
		t.Errorf("expected 1 success, got %d", successCount)
	}
	if existsCount != len(codes)-1 {
		t.Errorf("expected %d ErrOriginalExists, got %d", len(codes)-1, existsCount)
	}

	_, err := repo.GetByOriginal(ctx, testURL)
	if err != nil {
		t.Errorf("URL should be stored: %v", err)
	}
}
