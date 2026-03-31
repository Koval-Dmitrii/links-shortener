package postgres

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
	"github.com/Koval-Dmitrii/links-shortener/internal/repository/postgres/sqlcgen"
	"github.com/jackc/pgx/v5/pgconn"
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
	err := r.queries.CreateLink(ctx, sqlcgen.CreateLinkParams{
		Code:        code,
		OriginalUrl: originalURL,
	})

	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // 23505 = unique_violation
		switch pgErr.ConstraintName {
		case "links_pkey":
			return apperrors.ErrCodeExists
		case "links_original_url_key":
			return apperrors.ErrOriginalExists
		default:
			if strings.Contains(pgErr.Detail, "(code)") {
				return apperrors.ErrCodeExists
			}
			if strings.Contains(pgErr.Detail, "(original_url)") {
				return apperrors.ErrOriginalExists
			}
		}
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
