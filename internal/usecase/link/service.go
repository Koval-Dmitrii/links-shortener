package link

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
)

const maxCreateAttempts = 128

//go:generate mockgen -source=service.go -destination=mocks/repository_mock.go -package=mocks
type Repository interface {
	Create(ctx context.Context, code, originalURL string) error
	GetByCode(ctx context.Context, code string) (string, error)
	GetByOriginal(ctx context.Context, originalURL string) (string, error)
}

type Service struct {
	repository Repository
	generator  Generator
	baseURL    string
	codeLength int
	alphabet   string
}

type ShortenResult struct {
	Code     string
	ShortURL string
}

func NewService(repository Repository, generator Generator, baseURL string, codeLength int, alphabet string) (*Service, error) {
	if repository == nil {
		return nil, errors.New("repository is nil")
	}
	if generator == nil {
		return nil, errors.New("generator is nil")
	}

	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("baseURL is empty")
	}
	if codeLength <= 0 {
		return nil, errors.New("code length must be positive")
	}
	if len(alphabet) == 0 {
		return nil, errors.New("alphabet is empty")
	}

	return &Service{
		repository: repository,
		generator:  generator,
		baseURL:    strings.TrimRight(baseURL, "/"),
		codeLength: codeLength,
		alphabet:   alphabet,
	}, nil
}

func (s *Service) Shorten(ctx context.Context, rawURL string) (ShortenResult, error) {
	normalizedURL, err := NormalizeURL(rawURL)
	if err != nil {
		return ShortenResult{}, err
	}

	code, err := s.repository.GetByOriginal(ctx, normalizedURL)
	if err == nil {
		return s.makeResult(code), nil
	}

	if !errors.Is(err, apperrors.ErrLinkNotFound) {
		return ShortenResult{}, err
	}

	for attempt := 0; attempt < maxCreateAttempts; attempt++ {
		code, err = s.generator.Generate(ctx)
		if err != nil {
			return ShortenResult{}, fmt.Errorf("generate code: %w", err)
		}

		if !IsCodeValid(code, s.codeLength, s.alphabet) {
			return ShortenResult{}, apperrors.ErrInvalidCode
		}

		err = s.repository.Create(ctx, code, normalizedURL)
		if err == nil {
			return s.makeResult(code), nil
		}

		if errors.Is(err, apperrors.ErrCodeExists) {
			continue
		}

		if errors.Is(err, apperrors.ErrOriginalExists) {
			storedCode, getErr := s.repository.GetByOriginal(ctx, normalizedURL)
			if getErr != nil {
				return ShortenResult{}, getErr
			}
			return s.makeResult(storedCode), nil
		}

		return ShortenResult{}, err
	}

	return ShortenResult{}, apperrors.ErrGenerateExhaust
}

func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	code = strings.TrimSpace(code)

	if !IsCodeValid(code, s.codeLength, s.alphabet) {
		return "", apperrors.ErrInvalidCode
	}

	return s.repository.GetByCode(ctx, code)
}

func (s *Service) makeResult(code string) ShortenResult {
	return ShortenResult{
		Code:     code,
		ShortURL: s.baseURL + "/" + code,
	}
}
