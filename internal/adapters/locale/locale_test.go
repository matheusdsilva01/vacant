package locale_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"vacant/internal/adapters/config"
	"vacant/internal/adapters/discord"
	"vacant/internal/adapters/locale"
	"vacant/internal/app"
)

const specDir = "../../../specs/004-publish-jobs/contracts/messages"

func TestEveryConfiguredLocaleLoadsABundleThatBuildsTheRendererAndTheTags(t *testing.T) {
	for _, name := range config.MessageLocales() {
		t.Run(name, func(t *testing.T) {
			messages, err := locale.Load(name)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			renderer, err := app.NewPostRenderer(messages)
			if err != nil || reflect.ValueOf(renderer).IsZero() {
				t.Fatalf("NewPostRenderer = %+v, %v; want a renderer", renderer, err)
			}
			names, err := app.NewTagNames(messages)
			if err != nil || len(names.All()) != 20 {
				t.Fatalf("NewTagNames = %+v, %v; want 20 names", names, err)
			}
			for _, key := range []string{discord.MessageRefused, discord.MessageSetupDone, discord.MessagePreviewDone} {
				if messages[key] == "" {
					t.Errorf("bundle lacks %s", key)
				}
			}
		})
	}
}

func TestAnUnknownLocaleIsRefused(t *testing.T) {
	messages, err := locale.Load("fr")
	if !errors.Is(err, locale.ErrUnknownLocale) {
		t.Fatalf("Load = %v, %v; want ErrUnknownLocale", messages, err)
	}
}

func TestTheEmbeddedBundlesAreCopiesOfTheSpecFiles(t *testing.T) {
	for _, name := range config.MessageLocales() {
		t.Run(name, func(t *testing.T) {
			specPath := filepath.Join(specDir, name+".yaml")
			embeddedPath := filepath.Join("messages", name+".yaml")
			spec, err := os.ReadFile(filepath.Clean(specPath))
			if err != nil {
				t.Fatalf("read %s: %v", specPath, err)
			}
			embedded, err := os.ReadFile(filepath.Clean(embeddedPath))
			if err != nil {
				t.Fatalf("read %s: %v", embeddedPath, err)
			}
			if !bytes.Equal(spec, embedded) {
				t.Fatalf("the embedded copy internal/adapters/locale/messages/%[1]s.yaml differs from "+
					"specs/004-publish-jobs/contracts/messages/%[1]s.yaml: the spec file is the source, "+
					"so copy the spec file over the embedded copy", name)
			}
		})
	}
}
