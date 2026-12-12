package app_test

import (
	"testing"

	"vacant/internal/app"
)

func TestExtractCountry(t *testing.T) {
	cases := []struct {
		location string
		want     string
	}{
		{"Sao Paulo, Brasil", "BR"},
		{"Remote, Portugal", "PT"},
		{"S\xc3\xa3o Paulo, Brasil", "BR"},
		{"Brazil", "BR"},
		{"BRAZIL (Remote)", "BR"},
		{"Rio de Janeiro - Brasil", "BR"},
		{"Lisboa / Portugal", "PT"},
		{"Remote - United States", "US"},
		{"New York, USA", "US"},
		{"London, United Kingdom", "GB"},
		{"Berlin, Germany", "DE"},
		{"Berlim, Alemanha", "DE"},
		{"Madrid, Espa\xc3\xb1a", "ES"},
		{"Ciudad de M\xc3\xa9xico, M\xc3\xa9xico", "MX"},
		{"Toronto, Canada", "CA"},
		{"Buenos Aires, Argentina", "AR"},
		{"Tokyo, Japan", "JP"},
		{"  portugal  ", "PT"},
		{"Brasil; Brasil", "BR"},
	}
	for _, c := range cases {
		t.Run(c.location, func(t *testing.T) {
			country, ok := app.ExtractCountry(c.location)
			if !ok {
				t.Fatalf("ExtractCountry(%q) found no country", c.location)
			}
			if country.Code() != c.want {
				t.Fatalf("ExtractCountry(%q) = %s, want %s", c.location, country.Code(), c.want)
			}
		})
	}
}

func TestExtractCountryFindsNoCountryWhenNothingIsClear(t *testing.T) {
	locations := []string{
		"",
		"   ",
		"Remote",
		"Worldwide",
		"Anywhere",
		"Austin, TX",
		"Remote, CA",
		"Brazil or Portugal",
		"Brasil, Portugal",
		"Sao Paulo",
		"Atlantis",
	}
	for _, location := range locations {
		t.Run(location, func(t *testing.T) {
			if country, ok := app.ExtractCountry(location); ok {
				t.Fatalf("ExtractCountry(%q) = %s, want no country", location, country.Code())
			}
		})
	}
}

func TestExtractContentLanguage(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{
			"portuguese posting",
			"Estamos buscando uma pessoa desenvolvedora para atuar com Java em nossa equipe. Voce vai trabalhar remoto.",
			"pt",
		},
		{
			"portuguese with accents",
			"Somos uma empresa de tecnologia e buscamos algu\xc3\xa9m com experi\xc3\xaancia em backend para a nossa equipe.",
			"pt",
		},
		{
			"english posting",
			"We are looking for a backend engineer to join our team. You will work with Java and SQL.",
			"en",
		},
		{
			"english job description",
			"About the role: the company is hiring and you have experience with the stack of our product.",
			"en",
		},
		{
			"spanish posting",
			"Buscamos un desarrollador con experiencia en backend para nuestro equipo. Usted trabajara con los datos del cliente.",
			"es",
		},
		{
			"mostly english with a portuguese word",
			"We are looking for a developer to join our team. You will work with the platform for remoto clients.",
			"en",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			language, ok := app.ExtractContentLanguage(c.text)
			if !ok {
				t.Fatalf("ExtractContentLanguage(%q) found no language", c.text)
			}
			if language.Primary() != c.want {
				t.Fatalf("language %s, want %s", language.Primary(), c.want)
			}
		})
	}
}

func TestExtractContentLanguageFindsNoLanguageWhenNothingIsClear(t *testing.T) {
	cases := map[string]string{
		"empty":           "",
		"spaces":          "   ",
		"only a title":    "Java Developer",
		"too few words":   "backend remoto",
		"digits":          "12345 67890",
		"other language":  "Wir suchen einen Entwickler f\xc3\xbcr unser Team in Berlin mit Erfahrung in Java und SQL.",
		"mixed postings":  "We are looking for a developer with experience in the team. Estamos buscando uma pessoa para a equipe com voce.",
		"proper nouns":    "Kubernetes Terraform Docker PostgreSQL Redis Kafka",
		"two weak signal": "para the",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			if language, ok := app.ExtractContentLanguage(text); ok {
				t.Fatalf("ExtractContentLanguage(%q) = %s, want no language", text, language.Primary())
			}
		})
	}
}
