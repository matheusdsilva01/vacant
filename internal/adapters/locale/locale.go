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

var ErrUnknownLocale = errors.New("unknown locale")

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
