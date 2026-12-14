package config

import (
	"context"
	"fmt"

	"vacant/internal/app"
	"vacant/internal/domain"
)

func LoadClassifierAliases(ctx context.Context, path string) (app.ClassifierAliases, error) {
	data, err := readAliases(ctx, path)
	if err != nil {
		return app.ClassifierAliases{}, fmt.Errorf("classifier aliases: %w", err)
	}
	aliases, err := ParseClassifierAliases(data)
	if err != nil {
		return app.ClassifierAliases{}, fmt.Errorf("load classifier aliases %s: %w", path, err)
	}
	return aliases, nil
}

func ParseClassifierAliases(data []byte) (app.ClassifierAliases, error) {
	f, err := decodeAliases(data)
	if err != nil {
		return app.ClassifierAliases{}, err
	}
	areas, err := parseAliasSets("areas", f.Areas, domain.ParseArea)
	if err != nil {
		return app.ClassifierAliases{}, err
	}
	levels, err := parseAliasSets("levels", f.Levels, domain.ParseLevel)
	if err != nil {
		return app.ClassifierAliases{}, err
	}
	contractTypes, err := parseAliasSets("contract_types", f.ContractTypes, domain.ParseContractType)
	if err != nil {
		return app.ClassifierAliases{}, err
	}
	workModels, err := parseAliasSets("work_models", f.WorkModels, domain.ParseWorkModel)
	if err != nil {
		return app.ClassifierAliases{}, err
	}
	return app.ClassifierAliases{Areas: areas, Levels: levels, ContractTypes: contractTypes, WorkModels: workModels}, nil
}
