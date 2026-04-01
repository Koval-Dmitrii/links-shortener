package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
	"github.com/Koval-Dmitrii/links-shortener/internal/repository/postgres/sqlcgen"
)

type postgresRepository struct {
	queries *sqlcgen.Queries
}

func NewPostgresRepository(db sqlcgen.DBTX) *postgresRepository {
	return &postgresRepository{
		queries: sqlcgen.New(db),
	}
}

func (r *postgresRepository) Create(ctx context.Context, code, originalURL string) error {
	returnedCode, err := r.queries.CreateLink(ctx, sqlcgen.CreateLinkParams{
		Code:        code,
		OriginalUrl: originalURL,
	})

	if err == nil {
		if returnedCode != code {
			return apperrors.ErrOriginalExists
		}
		return nil
	}

	return err
}

func (r *postgresRepository) GetByCode(ctx context.Context, code string) (string, error) {
	originalURL, err := r.queries.GetOriginalByCode(ctx, code)

	if err == nil {
		return originalURL, nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return "", apperrors.ErrLinkNotFound
	}

	return "", err
}

func (r *postgresRepository) GetByOriginal(ctx context.Context, originalURL string) (string, error) {
	code, err := r.queries.GetCodeByOriginal(ctx, originalURL)

	if err == nil {
		return code, nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return "", apperrors.ErrLinkNotFound
	}

	return "", err
}
