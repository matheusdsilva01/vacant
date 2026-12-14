package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v4"

	"vacant/internal/app"
	"vacant/internal/domain"
)

type stackAliasesFile struct {
	Languages  map[string]aliasSetFile `yaml:"languages"`
	Frameworks map[string]aliasSetFile `yaml:"frameworks"`
}

type aliasSetFile struct {
	Names []string `yaml:"names"`
	Exact []string `yaml:"exact"`
}

func LoadStackAliases(ctx context.Context, path string) (app.StackAliases, error) {
	if err := ctx.Err(); err != nil {
		return app.StackAliases{}, fmt.Errorf("load stack aliases: %w", err)
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return app.StackAliases{}, fmt.Errorf("load stack aliases: %w", err)
	}
	aliases, err := ParseStackAliases(data)
	if err != nil {
		return app.StackAliases{}, fmt.Errorf("load stack aliases %s: %w", path, err)
	}
	return aliases, nil
}

func ParseStackAliases(data []byte) (app.StackAliases, error) {
	var f stackAliasesFile
	if err := yaml.Load(data, &f, yaml.WithKnownFields()); err != nil {
		return app.StackAliases{}, fmt.Errorf("decode stack aliases: %w", err)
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

func parseAliasSets[K comparable](key string, in map[string]aliasSetFile, parse func(string) (K, error)) (map[K]app.AliasSet, error) {
	out := make(map[K]app.AliasSet, len(in))
	for name, set := range in {
		value, err := parse(name)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", key, name, err)
		}
		if _, dup := out[value]; dup {
			return nil, fmt.Errorf("%s.%s: the value is listed twice", key, name)
		}
		out[value] = app.AliasSet{Names: set.Names, Exact: set.Exact}
	}
	return out, nil
}
