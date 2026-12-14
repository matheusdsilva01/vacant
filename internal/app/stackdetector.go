package app

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"vacant/internal/domain"
)

var ErrInvalidStackAliases = errors.New("invalid stack aliases")

type AliasSet struct {
	Names    []string
	Exact    []string
	Fallback bool
}

type StackAliases struct {
	Languages  map[domain.ProgrammingLanguage]AliasSet
	Frameworks map[domain.Framework]AliasSet
}

type Stack struct {
	Languages  []domain.ProgrammingLanguage
	Frameworks []domain.Framework
}

type stackAlias struct {
	text  string
	exact bool
	open  bool
}

type aliasEntry struct {
	aliases  []stackAlias
	fallback bool
}

type StackDetector struct {
	languages  map[domain.ProgrammingLanguage]aliasEntry
	frameworks map[domain.Framework]aliasEntry
}

func NewStackDetector(aliases StackAliases) (*StackDetector, error) {
	languages, err := compileAliases(ErrInvalidStackAliases, "language", aliases.Languages, domain.ProgrammingLanguages())
	if err != nil {
		return nil, err
	}
	frameworks, err := compileAliases(ErrInvalidStackAliases, "framework", aliases.Frameworks, domain.Frameworks())
	if err != nil {
		return nil, err
	}
	return &StackDetector{languages: languages, frameworks: frameworks}, nil
}

func compileAliases[K ~string](invalid error, kind string, in map[K]AliasSet, catalog []K) (map[K]aliasEntry, error) {
	for _, key := range slices.Sorted(maps.Keys(in)) {
		if !slices.Contains(catalog, key) {
			return nil, fmt.Errorf("%w: %s %q is not in the catalog", invalid, kind, key)
		}
	}
	out := make(map[K]aliasEntry, len(catalog))
	owner := map[string]K{}
	for _, value := range catalog {
		compiled, err := compileAliasSet(in[value])
		if err != nil {
			return nil, fmt.Errorf("%w: %s %q: %w", invalid, kind, value, err)
		}
		if len(compiled) == 0 {
			return nil, fmt.Errorf("%w: %s %q has no alias", invalid, kind, value)
		}
		for _, alias := range compiled {
			key := aliasKey(alias)
			if first, taken := owner[key]; taken {
				return nil, fmt.Errorf("%w: %q names both %s %q and %q", invalid, alias.text, kind, first, value)
			}
			owner[key] = value
		}
		out[value] = aliasEntry{aliases: compiled, fallback: in[value].Fallback}
	}
	return out, nil
}

func aliasKey(alias stackAlias) string {
	if alias.exact {
		return "exact:" + alias.text
	}
	if alias.open {
		return "name:" + alias.text + "*"
	}
	return "name:" + alias.text
}

func compileAliasSet(set AliasSet) ([]stackAlias, error) {
	var out []stackAlias
	for _, name := range set.Names {
		text := collapseSpaces(name)
		open := strings.HasSuffix(text, "*")
		text = strings.TrimSpace(strings.TrimSuffix(text, "*"))
		if text == "" {
			return nil, fmt.Errorf("blank name %q", name)
		}
		out = append(out, stackAlias{text: strings.ToLower(text), open: open})
	}
	for _, exact := range set.Exact {
		text := collapseSpaces(exact)
		if text == "" {
			return nil, fmt.Errorf("blank exact text %q", exact)
		}
		out = append(out, stackAlias{text: text, exact: true})
	}
	return out, nil
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func (d *StackDetector) Detect(text string) Stack {
	normalized := collapseSpaces(text)
	lowered := strings.ToLower(normalized)
	var stack Stack
	for _, framework := range domain.Frameworks() {
		aliases := d.frameworks[framework].aliases
		if mentionsAny(normalized, lowered, aliases) {
			stack.Frameworks = append(stack.Frameworks, framework)
		}
		normalized, lowered = maskAll(normalized, lowered, aliases)
	}
	for _, language := range domain.ProgrammingLanguages() {
		if mentionsAny(normalized, lowered, d.languages[language].aliases) {
			stack.Languages = append(stack.Languages, language)
		}
	}
	return stack
}

func haystackFor(alias stackAlias, normalized, lowered string) string {
	if alias.exact {
		return normalized
	}
	return lowered
}

func mentionsAny(normalized, lowered string, aliases []stackAlias) bool {
	for _, alias := range aliases {
		if len(findMentions(haystackFor(alias, normalized, lowered), alias)) > 0 {
			return true
		}
	}
	return false
}

func maskAll(normalized, lowered string, aliases []stackAlias) (string, string) {
	for _, alias := range aliases {
		masked := maskMentions(haystackFor(alias, normalized, lowered), alias)
		if alias.exact {
			normalized = masked
		} else {
			lowered = masked
		}
	}
	return normalized, lowered
}

func maskMentions(haystack string, alias stackAlias) string {
	spans := findMentions(haystack, alias)
	if len(spans) == 0 {
		return haystack
	}
	masked := []byte(haystack)
	for _, span := range spans {
		for i := span[0]; i < span[1]; i++ {
			masked[i] = ' '
		}
	}
	return string(masked)
}

func findMentions(haystack string, alias stackAlias) [][2]int {
	var spans [][2]int
	for from := 0; from < len(haystack); {
		at := strings.Index(haystack[from:], alias.text)
		if at < 0 {
			break
		}
		start := from + at
		end := start + len(alias.text)
		if startsAtBoundary(haystack[:start]) && (alias.open || endsAtBoundary(haystack[end:], alias.text)) {
			spans = append(spans, [2]int{start, end})
			from = end
			continue
		}
		from = start + 1
	}
	return spans
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func startsAtBoundary(before string) bool {
	return strings.TrimRightFunc(before, isWordRune) == before && !strings.HasSuffix(before, ".")
}

func endsAtBoundary(after, text string) bool {
	if strings.TrimLeftFunc(after, isWordRune) != after {
		return false
	}
	singleLetter := len(text) == 1
	return !singleLetter || !strings.HasPrefix(after, "+") && !strings.HasPrefix(after, "#")
}
