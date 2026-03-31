package config

import (
	"testing"
)

const (
	testBaseURL     = "http://localhost:8080"
	defaultAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
)

func setBaseEnv(t *testing.T) {
	t.Helper()

	t.Setenv("BASE_URL", testBaseURL)
	t.Setenv("STORAGE", "inmemory")
}

func setEnvMap(t *testing.T, env map[string]string) {
	t.Helper()

	for key, value := range env {
		t.Setenv(key, value)
	}
}

func TestNewCodeConfigDefaults(t *testing.T) {
	setBaseEnv(t)

	cfg, err := New()
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	if cfg.CodeLength != 10 {
		t.Fatalf("unexpected CodeLength: %d", cfg.CodeLength)
	}
	if cfg.CodeAlphabet == "" {
		t.Fatal("CodeAlphabet should not be empty")
	}
}

func TestNewCodeConfigValidation(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{
			name: "invalid code length",
			env: map[string]string{
				"CODE_LENGTH":   "2",
				"CODE_ALPHABET": defaultAlphabet,
			},
		},
		{
			name: "code length too large for DB schema",
			env: map[string]string{
				"CODE_LENGTH":   "11",
				"CODE_ALPHABET": defaultAlphabet,
			},
		},
		{
			name: "alphabet too short",
			env: map[string]string{
				"CODE_LENGTH":   "10",
				"CODE_ALPHABET": "abc",
			},
		},
		{
			name: "alphabet duplicate symbols",
			env: map[string]string{
				"CODE_LENGTH":   "10",
				"CODE_ALPHABET": "abcdeafghijk",
			},
		},
		{
			name: "invalid HTTP timeout values",
			env: map[string]string{
				"CODE_LENGTH":               "10",
				"CODE_ALPHABET":             defaultAlphabet,
				"HTTP_READ_TIMEOUT_SECONDS": "0",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			setBaseEnv(t)
			setEnvMap(t, tc.env)

			_, err := New()
			if err == nil {
				t.Fatalf("expected error for %q", tc.name)
			}
		})
	}
}
