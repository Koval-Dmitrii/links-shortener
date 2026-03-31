package link

import (
	"context"
	"crypto/rand"
	"fmt"
	"unicode/utf8"
)

//go:generate mockgen -source=generator.go -destination=mocks/generator_mock.go -package=mocks
type Generator interface {
	Generate(ctx context.Context) (string, error)
}

type RandomGenerator struct {
	length   int
	alphabet []byte
}

func NewRandomGenerator(length int, alphabet string) (*RandomGenerator, error) {
	if length <= 0 {
		return nil, fmt.Errorf("invalid code length: %d", length)
	}
	if len(alphabet) == 0 {
		return nil, fmt.Errorf("alphabet cannot be empty")
	}
	if utf8.RuneCountInString(alphabet) != len(alphabet) {
		return nil, fmt.Errorf("alphabet must contain single-byte characters only")
	}
	if len(alphabet) > 256 {
		return nil, fmt.Errorf("alphabet too large: %d (max 256)", len(alphabet))
	}

	seen := make(map[byte]struct{}, len(alphabet))
	for i := range len(alphabet) {
		ch := alphabet[i]
		if _, exists := seen[ch]; exists {
			return nil, fmt.Errorf("alphabet contains duplicate character %q", ch)
		}
		seen[ch] = struct{}{}
	}

	return &RandomGenerator{
		length:   length,
		alphabet: []byte(alphabet),
	}, nil
}

func (g *RandomGenerator) Generate(_ context.Context) (string, error) {
	result := make([]byte, g.length)

	alphabetSize := len(g.alphabet)

	maxRandomByte := 255 - (256 % alphabetSize)

	for i := 0; i < g.length; {
		var randomByte [1]byte
		if _, err := rand.Read(randomByte[:]); err != nil {
			return "", fmt.Errorf("generate random byte: %w", err)
		}

		// rejection sampling для защиты от modulo bias
		randomValue := int(randomByte[0])
		if randomValue > maxRandomByte {
			continue
		}

		result[i] = g.alphabet[randomValue%alphabetSize]

		i++
	}

	return string(result), nil
}

func IsCodeValid(code string, expectedLength int, alphabet string) bool {
	if expectedLength <= 0 || len(code) != expectedLength {
		return false
	}
	if len(alphabet) == 0 {
		return false
	}

	allowed := make(map[rune]struct{}, len(alphabet))
	for _, ch := range alphabet {
		allowed[ch] = struct{}{}
	}

	for _, char := range code {
		if _, ok := allowed[char]; !ok {
			return false
		}
	}

	return true
}
