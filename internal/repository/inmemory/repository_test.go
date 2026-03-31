package inmemory

import (
	"errors"
	"testing"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
)

func TestRepositoryCreateAndGet(t *testing.T) {
	t.Parallel()

	repo := NewInMemoryRepository()

	if err := repo.Create(t.Context(), "Abcdef123_", "https://example.com/"); err != nil {
		t.Fatalf("create: %v", err)
	}

	originalURL, err := repo.GetByCode(t.Context(), "Abcdef123_")
	if err != nil {
		t.Fatalf("get by code: %v", err)
	}
	if originalURL != "https://example.com/" {
		t.Fatalf("unexpected url: %s", originalURL)
	}

	code, err := repo.GetByOriginal(t.Context(), "https://example.com/")
	if err != nil {
		t.Fatalf("get by original: %v", err)
	}
	if code != "Abcdef123_" {
		t.Fatalf("unexpected code: %s", code)
	}
}

func TestRepositoryCreateConflicts(t *testing.T) {
	t.Parallel()

	repo := NewInMemoryRepository()
	if err := repo.Create(t.Context(), "Abcdef123_", "https://example.com/"); err != nil {
		t.Fatalf("create: %v", err)
	}

	if err := repo.Create(t.Context(), "Abcdef123_", "https://another.com/"); !errors.Is(err, apperrors.ErrCodeExists) {
		t.Fatalf("expected ErrCodeExists, got %v", err)
	}

	if err := repo.Create(t.Context(), "Qwerty123_", "https://example.com/"); !errors.Is(err, apperrors.ErrOriginalExists) {
		t.Fatalf("expected ErrOriginalExists, got %v", err)
	}
}

func TestRepositoryGetNotFound(t *testing.T) {
	t.Parallel()

	repo := NewInMemoryRepository()

	if _, err := repo.GetByCode(t.Context(), "Abcdef123_"); !errors.Is(err, apperrors.ErrLinkNotFound) {
		t.Fatalf("expected ErrLinkNotFound, got %v", err)
	}

	if _, err := repo.GetByOriginal(t.Context(), "https://example.com/"); !errors.Is(err, apperrors.ErrLinkNotFound) {
		t.Fatalf("expected ErrLinkNotFound, got %v", err)
	}
}
