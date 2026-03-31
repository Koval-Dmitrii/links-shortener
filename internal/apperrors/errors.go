package apperrors

import "errors"

var (
	ErrInvalidURL       = errors.New("invalid url")
	ErrInvalidCode      = errors.New("invalid short code")
	ErrLinkNotFound     = errors.New("link not found")
	ErrCodeExists       = errors.New("short code already exists")
	ErrOriginalExists   = errors.New("original url already exists")
	ErrGenerateExhaust  = errors.New("failed to generate unique short code")
	ErrInvalidInputBody = errors.New("invalid request body")
)
