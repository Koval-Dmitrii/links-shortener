package inmemory

import (
	"context"
	"sync"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
)

type inMemoryRepository struct {
	mx        sync.RWMutex
	codeToURL map[string]string
	URLToCode map[string]string
}

func NewInMemoryRepository() *inMemoryRepository {
	return &inMemoryRepository{
		codeToURL: make(map[string]string),
		URLToCode: make(map[string]string),
	}
}

func (r *inMemoryRepository) Create(_ context.Context, code, originalURL string) error {
	r.mx.Lock()
	defer r.mx.Unlock()

	if _, exists := r.URLToCode[originalURL]; exists {
		return apperrors.ErrOriginalExists
	}

	if _, exists := r.codeToURL[code]; exists {
		return apperrors.ErrCodeExists
	}

	r.codeToURL[code] = originalURL
	r.URLToCode[originalURL] = code

	return nil
}

func (r *inMemoryRepository) GetByCode(_ context.Context, code string) (string, error) {
	r.mx.RLock()
	defer r.mx.RUnlock()

	originalURL, exists := r.codeToURL[code]
	if !exists {
		return "", apperrors.ErrLinkNotFound
	}

	return originalURL, nil
}

func (r *inMemoryRepository) GetByOriginal(_ context.Context, originalURL string) (string, error) {
	r.mx.RLock()
	defer r.mx.RUnlock()

	code, exists := r.URLToCode[originalURL]
	if !exists {
		return "", apperrors.ErrLinkNotFound
	}

	return code, nil
}
