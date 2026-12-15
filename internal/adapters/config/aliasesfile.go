package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v4"

	"vacant/internal/app"
)

type aliasesFile struct {
	Languages     map[string]aliasSetFile `yaml:"languages"`
	Frameworks    map[string]aliasSetFile `yaml:"frameworks"`
	Areas         map[string]aliasSetFile `yaml:"areas"`
	Levels        map[string]aliasSetFile `yaml:"levels"`
	ContractTypes map[string]aliasSetFile `yaml:"contract_types"`
	WorkModels    map[string]aliasSetFile `yaml:"work_models"`
}

type aliasSetFile struct {
	Names    []string `yaml:"names"`
	Exact    []string `yaml:"exact"`
	Fallback bool     `yaml:"fallback"`
}

func readAliases(ctx context.Context, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("load aliases: %w", err)
	}
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("load aliases: %w", err)
	}
	return data, nil
}

func decodeAliases(data []byte) (aliasesFile, error) {
	var f aliasesFile
	if err := yaml.Load(data, &f, yaml.WithKnownFields()); err != nil {
		return aliasesFile{}, fmt.Errorf("decode aliases: %w", err)
	}
	return f, nil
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
		out[value] = app.AliasSet{Names: set.Names, Exact: set.Exact, Fallback: set.Fallback}
	}
	return out, nil
}
