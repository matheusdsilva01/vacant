package config

import (
	"context"
	"fmt"

	"vacant/internal/app"
	"vacant/internal/domain"
)

func LoadStackAliases(ctx context.Context, path string) (app.StackAliases, error) {
	data, err := readAliases(ctx, path)
	if err != nil {
		return app.StackAliases{}, fmt.Errorf("stack aliases: %w", err)
	}
	aliases, err := ParseStackAliases(data)
	if err != nil {
		return app.StackAliases{}, fmt.Errorf("load stack aliases %s: %w", path, err)
	}
	return aliases, nil
}

func ParseStackAliases(data []byte) (app.StackAliases, error) {
	f, err := decodeAliases(data)
	if err != nil {
		return app.StackAliases{}, err
	}
	languages, err := parseAliasSets("languages", f.Languages, domain.ParseProgrammingLanguage)
	if err != nil {
		return app.StackAliases{}, err
	}
	frameworks, err := parseAliasSets("frameworks", f.Frameworks, domain.ParseFramework)
	if err != nil {
		return app.StackAliases{}, err
	}
	return app.StackAliases{Languages: languages, Frameworks: frameworks}, nil
}
