package testkit

import (
	"fmt"
	"testing"

	"vacant/internal/app"
)

const firstTestEmoji = 0x1F600

func TagCodePoints() map[string]string {
	table := map[string]string{}
	for i, key := range app.TagMessageKeys() {
		table[key] = fmt.Sprintf("U+%X", firstTestEmoji+i)
	}
	return table
}

func TagEmoji(t testing.TB) app.TagEmoji {
	t.Helper()
	emoji, err := app.NewTagEmoji(TagCodePoints())
	if err != nil {
		t.Fatalf("NewTagEmoji: %v", err)
	}
	return emoji
}

func EmojiOf(t testing.TB, value string) string {
	t.Helper()
	names, err := app.NewTagNames(TagMessages())
	if err != nil {
		t.Fatalf("NewTagNames: %v", err)
	}
	for _, tag := range names.Tags(TagEmoji(t)) {
		if tag.Name == TagName(value) {
			return tag.Emoji
		}
	}
	t.Fatalf("no tag for %q", value)
	return ""
}
