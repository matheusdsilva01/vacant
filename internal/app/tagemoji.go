package app

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

var ErrInvalidTagEmoji = errors.New("invalid tag emoji table")

const (
	codePointPrefix        = "U+"
	upperHexDigits         = "0123456789ABCDEF"
	zeroWidthJoiner        = 0x200D
	firstVariationSelector = 0xFE00
	lastVariationSelector  = 0xFE0F
)

type TagEmoji struct {
	characters map[string]string
}

func NewTagEmoji(codePoints map[string]string) (TagEmoji, error) {
	keys := TagMessageKeys()
	if len(codePoints) != len(keys) {
		return TagEmoji{}, fmt.Errorf("%w: %d entries, want %d", ErrInvalidTagEmoji, len(codePoints), len(keys))
	}
	characters := make(map[string]string, len(keys))
	owner := make(map[string]string, len(keys))
	for _, key := range keys {
		text, ok := codePoints[key]
		if !ok {
			return TagEmoji{}, fmt.Errorf("%w: no emoji for %s", ErrInvalidTagEmoji, key)
		}
		character, err := characterOf(text)
		if err != nil {
			return TagEmoji{}, fmt.Errorf("%w: %s: %w", ErrInvalidTagEmoji, key, err)
		}
		if other, taken := owner[character]; taken {
			return TagEmoji{}, fmt.Errorf("%w: %s and %s share %s", ErrInvalidTagEmoji, other, key, text)
		}
		owner[character] = key
		characters[key] = character
	}
	return TagEmoji{characters: characters}, nil
}

func characterOf(text string) (string, error) {
	digits, ok := strings.CutPrefix(text, codePointPrefix)
	if !ok || digits == "" || strings.Trim(digits, upperHexDigits) != "" {
		return "", fmt.Errorf("%q is not one code point written as U+ and upper case hex", text)
	}
	value, err := strconv.ParseInt(digits, 16, 32)
	if err != nil {
		return "", fmt.Errorf("%q is not a Unicode scalar value", text)
	}
	point := rune(value)
	if !utf8.ValidRune(point) {
		return "", fmt.Errorf("%q is not a Unicode scalar value", text)
	}
	if point == zeroWidthJoiner || (point >= firstVariationSelector && point <= lastVariationSelector) {
		return "", fmt.Errorf("%q is a joiner or a variation selector", text)
	}
	return string(point), nil
}

func (e TagEmoji) Of(key string) string { return e.characters[key] }
