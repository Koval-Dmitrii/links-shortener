package link

import "testing"

func TestNewRandomGenerator(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		length   int
		alphabet string
		wantErr  bool
	}{
		{
			name:     "zero length",
			length:   0,
			alphabet: testCodeAlphabet,
			wantErr:  true,
		},
		{
			name:     "empty alphabet",
			length:   testCodeLength,
			alphabet: "",
			wantErr:  true,
		},
		{
			name:     "duplicate alphabet symbols",
			length:   testCodeLength,
			alphabet: "aabc",
			wantErr:  true,
		},
		{
			name:     "multibyte alphabet symbols",
			length:   testCodeLength,
			alphabet: "abcд",
			wantErr:  true,
		},
		{
			name:     "valid config",
			length:   testCodeLength,
			alphabet: testCodeAlphabet,
			wantErr:  false,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewRandomGenerator(tc.length, tc.alphabet)
			if tc.wantErr && err == nil {
				t.Fatalf("expected error for case %q", tc.name)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error for case %q: %v", tc.name, err)
			}
		})
	}
}

func TestRandomGeneratorGenerate(t *testing.T) {
	t.Parallel()

	generator, err := NewRandomGenerator(testCodeLength, testCodeAlphabet)
	if err != nil {
		t.Fatalf("new generator: %v", err)
	}

	code, err := generator.Generate(t.Context())
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	if len(code) != testCodeLength {
		t.Fatalf("unexpected code length: %d", len(code))
	}
	if !IsCodeValid(code, testCodeLength, testCodeAlphabet) {
		t.Fatalf("generated invalid code: %s", code)
	}
}

func TestIsCodeValidFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		code string
		ok   bool
	}{
		{
			code: "Abcdef123_",
			ok:   true,
		},
		{
			code: "short",
			ok:   false,
		},
		{
			code: "too_long_code_here",
			ok:   false,
		},
		{
			code: "Abcdef123-",
			ok:   false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.code, func(t *testing.T) {
			t.Parallel()
			if got := IsCodeValid(tt.code, testCodeLength, testCodeAlphabet); got != tt.ok {
				t.Fatalf("IsCodeValid(%q)=%v want %v", tt.code, got, tt.ok)
			}
		})
	}
}
