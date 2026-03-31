package config

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/caarlos0/env/v10"
)

const (
	StorageInMemory = "inmemory"
	StoragePostgres = "postgres"

	RequiredCodeLength   = 10
	RequiredCodeAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)

type Config struct {
	HTTPAddr     string `env:"HTTP_ADDR" envDefault:":8080"`
	Storage      string `env:"STORAGE" envDefault:"inmemory"`
	BaseURL      string `env:"BASE_URL"`
	PostgresDSN  string `env:"POSTGRES_DSN"`
	CodeLength   int    `env:"CODE_LENGTH" envDefault:"10"`
	CodeAlphabet string `env:"CODE_ALPHABET" envDefault:"abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"`

	HTTPReadHeaderTimeoutSeconds int `env:"HTTP_READ_HEADER_TIMEOUT_SECONDS" envDefault:"5"`
	HTTPReadTimeoutSeconds       int `env:"HTTP_READ_TIMEOUT_SECONDS" envDefault:"10"`
	HTTPWriteTimeoutSeconds      int `env:"HTTP_WRITE_TIMEOUT_SECONDS" envDefault:"10"`
	HTTPIdleTimeoutSeconds       int `env:"HTTP_IDLE_TIMEOUT_SECONDS" envDefault:"120"`
	HTTPMaxHeaderBytes           int `env:"HTTP_MAX_HEADER_BYTES" envDefault:"1048576"`
	HTTPShutdownTimeoutSeconds   int `env:"HTTP_SHUTDOWN_TIMEOUT_SECONDS" envDefault:"30"`
}

func New() (*Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse env config: %w", err)
	}

	cfg.Storage = strings.ToLower(strings.TrimSpace(cfg.Storage))
	cfg.HTTPAddr = strings.TrimSpace(cfg.HTTPAddr)
	cfg.PostgresDSN = strings.TrimSpace(cfg.PostgresDSN)
	cfg.CodeAlphabet = strings.TrimSpace(cfg.CodeAlphabet)

	cfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("BASE_URL is required (cannot be empty)")
	}

	if cfg.Storage != StorageInMemory && cfg.Storage != StoragePostgres {
		return nil, fmt.Errorf("unsupported STORAGE=%q, expected %q or %q", cfg.Storage, StorageInMemory, StoragePostgres)
	}

	if cfg.CodeLength != RequiredCodeLength {
		return nil, fmt.Errorf("invalid CODE_LENGTH=%d, expected %d by specification", cfg.CodeLength, RequiredCodeLength)
	}

	if cfg.CodeAlphabet != RequiredCodeAlphabet {
		return nil, fmt.Errorf("invalid CODE_ALPHABET: expected %q by specification", RequiredCodeAlphabet)
	}
	charSet := make(map[rune]bool)
	for _, char := range cfg.CodeAlphabet {
		if charSet[char] {
			return nil, fmt.Errorf("invalid CODE_ALPHABET: duplicate character %q", char)
		}
		charSet[char] = true
	}

	if _, err := url.ParseRequestURI(cfg.BaseURL); err != nil {
		return nil, fmt.Errorf("invalid BASE_URL=%q: %w", cfg.BaseURL, err)
	}

	if cfg.Storage == StoragePostgres && cfg.PostgresDSN == "" {
		return nil, fmt.Errorf("POSTGRES_DSN must be set when STORAGE=%s", StoragePostgres)
	}

	if cfg.HTTPReadHeaderTimeoutSeconds <= 0 {
		return nil, fmt.Errorf("HTTP_READ_HEADER_TIMEOUT_SECONDS must be > 0")
	}
	if cfg.HTTPReadTimeoutSeconds <= 0 {
		return nil, fmt.Errorf("HTTP_READ_TIMEOUT_SECONDS must be > 0")
	}
	if cfg.HTTPWriteTimeoutSeconds <= 0 {
		return nil, fmt.Errorf("HTTP_WRITE_TIMEOUT_SECONDS must be > 0")
	}
	if cfg.HTTPIdleTimeoutSeconds <= 0 {
		return nil, fmt.Errorf("HTTP_IDLE_TIMEOUT_SECONDS must be > 0")
	}
	if cfg.HTTPMaxHeaderBytes <= 0 {
		return nil, fmt.Errorf("HTTP_MAX_HEADER_BYTES must be > 0")
	}
	if cfg.HTTPShutdownTimeoutSeconds <= 0 {
		return nil, fmt.Errorf("HTTP_SHUTDOWN_TIMEOUT_SECONDS must be > 0")
	}

	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")

	return &cfg, nil
}
