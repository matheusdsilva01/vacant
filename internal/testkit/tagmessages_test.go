package testkit_test

import (
	"testing"

	"vacant/internal/app"
	"vacant/internal/testkit"
)

func TestTagMessagesHoldADisplayNameForEveryTagKey(t *testing.T) {
	messages := testkit.TagMessages()

	if len(messages) != 20 {
		t.Fatalf("%d messages, want 20", len(messages))
	}
	for _, key := range app.TagMessageKeys() {
		if messages[key] == "" {
			t.Errorf("no display name for %s", key)
		}
	}
	if got := messages["post.tag.area.backend"]; got != testkit.TagName("backend") || got == "backend" {
		t.Errorf("backend display name = %q, want a name that differs from the catalog value", got)
	}
}
