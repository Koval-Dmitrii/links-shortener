package link

import (
	"errors"
	"testing"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
)

func TestNormalizeURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		want      string
		wantError error
	}{
		{
			name:  "normalizes host and adds slash",
			input: "HTTPS://Example.COM",
			want:  "https://example.com/",
		},
		{
			name:  "removes default port",
			input: "http://Example.com:80/path",
			want:  "http://example.com/path",
		},
		{
			name:  "keeps query and removes fragment",
			input: "https://example.com/path?x=1#frag",
			want:  "https://example.com/path?x=1",
		},
		{
			name:      "rejects empty",
			input:     "  ",
			wantError: apperrors.ErrInvalidURL,
		},
		{
			name:      "rejects invalid scheme",
			input:     "ftp://example.com/file",
			wantError: apperrors.ErrInvalidURL,
		},
		{
			name:      "rejects missing host",
			input:     "https:///path",
			wantError: apperrors.ErrInvalidURL,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NormalizeURL(tt.input)
			if tt.wantError != nil {
				if !errors.Is(err, tt.wantError) {
					t.Fatalf("expected %v, got %v", tt.wantError, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q want %q", got, tt.want)
			}
		})
	}
}
