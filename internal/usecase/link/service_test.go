package link

import (
	"context"
	"errors"
	"testing"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
	"github.com/Koval-Dmitrii/links-shortener/internal/usecase/link/mocks"
	"go.uber.org/mock/gomock"
)

func TestServiceShortenReturnsExistingLink(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	generator := mocks.NewMockGenerator(ctrl)

	repo.EXPECT().
		GetByOriginal(gomock.Any(), "https://example.com/").
		Return("Qwerty123_", nil)

	service, err := NewService(repo, generator, "http://localhost:8080", testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	result, err := service.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("shorten: %v", err)
	}
	if result.Code != "Qwerty123_" {
		t.Fatalf("unexpected code: %s", result.Code)
	}
	if result.ShortURL != "http://localhost:8080/Qwerty123_" {
		t.Fatalf("unexpected short url: %s", result.ShortURL)
	}
}

func TestServiceShortenCreatesAfterCollision(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	generator := mocks.NewMockGenerator(ctrl)

	repo.EXPECT().
		GetByOriginal(gomock.Any(), "https://example.com/path").
		Return("", apperrors.ErrLinkNotFound)

	gomock.InOrder(
		generator.EXPECT().Generate(gomock.Any()).Return("Dup_code_1", nil),
		generator.EXPECT().Generate(gomock.Any()).Return("NewCode_12", nil),
	)

	repo.EXPECT().
		Create(gomock.Any(), "Dup_code_1", "https://example.com/path").
		Return(apperrors.ErrCodeExists)
	repo.EXPECT().
		Create(gomock.Any(), "NewCode_12", "https://example.com/path").
		Return(nil)

	service, err := NewService(repo, generator, "http://localhost:8080", testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	result, err := service.Shorten(context.Background(), "https://example.com/path")
	if err != nil {
		t.Fatalf("shorten: %v", err)
	}
	if result.Code != "NewCode_12" {
		t.Fatalf("unexpected code: %s", result.Code)
	}
}

func TestServiceShortenInvalidGeneratedCode(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	generator := mocks.NewMockGenerator(ctrl)

	repo.EXPECT().
		GetByOriginal(gomock.Any(), "https://example.com/").
		Return("", apperrors.ErrLinkNotFound)
	generator.EXPECT().Generate(gomock.Any()).Return("bad", nil)

	service, err := NewService(repo, generator, "http://localhost:8080", testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	_, err = service.Shorten(context.Background(), "https://example.com")
	if !errors.Is(err, apperrors.ErrInvalidCode) {
		t.Fatalf("expected ErrInvalidCode, got %v", err)
	}
}

func TestServiceShortenExhaustsAttempts(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	generator := mocks.NewMockGenerator(ctrl)

	repo.EXPECT().
		GetByOriginal(gomock.Any(), "https://example.com/").
		Return("", apperrors.ErrLinkNotFound)

	generator.EXPECT().Generate(gomock.Any()).Return("Abcdef123_", nil).Times(maxCreateAttempts)
	repo.EXPECT().
		Create(gomock.Any(), "Abcdef123_", "https://example.com/").
		Return(apperrors.ErrCodeExists).
		Times(maxCreateAttempts)

	service, err := NewService(repo, generator, "http://localhost:8080", testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	_, err = service.Shorten(context.Background(), "https://example.com")
	if !errors.Is(err, apperrors.ErrGenerateExhaust) {
		t.Fatalf("expected ErrGenerateExhaust, got %v", err)
	}
}

func TestServiceResolveByCode(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	generator := mocks.NewMockGenerator(ctrl)

	repo.EXPECT().
		GetByCode(gomock.Any(), "Abcdef123_").
		Return("https://example.com/", nil)

	service, err := NewService(repo, generator, "http://localhost:8080", testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	urlValue, err := service.Resolve(context.Background(), "Abcdef123_")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if urlValue != "https://example.com/" {
		t.Fatalf("unexpected url: %s", urlValue)
	}
}

func TestServiceResolveRejectsInvalidCode(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	repo := mocks.NewMockRepository(ctrl)
	generator := mocks.NewMockGenerator(ctrl)

	service, err := NewService(repo, generator, "http://localhost:8080", testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	_, err = service.Resolve(context.Background(), "bad")
	if !errors.Is(err, apperrors.ErrInvalidCode) {
		t.Fatalf("expected ErrInvalidCode, got %v", err)
	}
}

func TestServiceShortenRaceOriginalExists(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repo := mocks.NewMockRepository(ctrl)
	generator := mocks.NewMockGenerator(ctrl)

	repo.EXPECT().
		GetByOriginal(gomock.Any(), "https://example.com/").
		Return("", apperrors.ErrLinkNotFound)
	generator.EXPECT().Generate(gomock.Any()).Return("RaceCode_1", nil)
	repo.EXPECT().
		Create(gomock.Any(), "RaceCode_1", "https://example.com/").
		Return(apperrors.ErrOriginalExists)
	repo.EXPECT().
		GetByOriginal(gomock.Any(), "https://example.com/").
		Return("FinalCode_1", nil)

	service, err := NewService(repo, generator, "http://localhost:8080", testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	result, err := service.Shorten(context.Background(), "https://example.com")
	if err != nil {
		t.Fatalf("shorten: %v", err)
	}
	if result.Code != "FinalCode_1" {
		t.Fatalf("unexpected code: %s", result.Code)
	}
	if result.ShortURL != "http://localhost:8080/FinalCode_1" {
		t.Fatalf("unexpected shortURL: %s", result.ShortURL)
	}
}
