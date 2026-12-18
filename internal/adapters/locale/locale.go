package locale

import (
	"embed"
	"errors"
	"fmt"

	"go.yaml.in/yaml/v4"

	"vacant/internal/app"
)

//go:embed messages/*.yaml
var bundles embed.FS

//go:embed tag-emoji.yaml
var tagEmojiFile embed.FS

var ErrUnknownLocale = errors.New("unknown locale")

func LoadTexts(name string) (app.Messages, app.TagEmoji, error) {
	messages, err := Load(name)
	if err != nil {
		return nil, app.TagEmoji{}, err
	}
	emoji, err := LoadTagEmoji()
	if err != nil {
		return nil, app.TagEmoji{}, err
	}
	return messages, emoji, nil
}

func LoadTagEmoji() (app.TagEmoji, error) {
	table, err := tagEmojiFile.ReadFile("tag-emoji.yaml")
	if err != nil {
		return app.TagEmoji{}, fmt.Errorf("tag emoji table: read: %w", err)
	}
	codePoints := map[string]string{}
	if err := yaml.Unmarshal(table, &codePoints); err != nil {
		return app.TagEmoji{}, fmt.Errorf("tag emoji table: decode: %w", err)
	}
	emoji, err := app.NewTagEmoji(codePoints)
	if err != nil {
		return app.TagEmoji{}, fmt.Errorf("tag emoji table: %w", err)
	}
	return emoji, nil
}

func Load(name string) (app.Messages, error) {
	data, err := bundles.ReadFile("messages/" + name + ".yaml")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrUnknownLocale, name)
	}
	messages, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("bundle %s: %w", name, err)
	}
	return messages, nil
}

func parse(data []byte) (app.Messages, error) {
	messages := app.Messages{}
	if err := yaml.Unmarshal(data, &messages); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if len(messages) == 0 {
		return nil, errors.New("the bundle has no message")
	}
	return messages, nil
}
