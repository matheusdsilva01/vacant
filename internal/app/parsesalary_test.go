package app_test

import (
	"testing"

	"vacant/internal/app"
	"vacant/internal/domain"
)

type salaryCase struct {
	text     string
	currency string
	lower    int64
	upper    int64
	period   domain.Period
}

func salaryCases() []salaryCase {
	return []salaryCase{
		{"R$ 9.000 a 12.000 por mes", "BRL", 900000, 1200000, domain.PeriodMonth},
		{"R$ 9.000 a 12.000", "BRL", 900000, 1200000, domain.PeriodMonth},
		{"R$ 9.000,50 por m\xc3\xaas", "BRL", 900050, 900050, domain.PeriodMonth},
		{"R$9000", "BRL", 900000, 900000, domain.PeriodMonth},
		{"R$ 9000,00/m\xc3\xaas", "BRL", 900000, 900000, domain.PeriodMonth},
		{"USD 80,000 per year", "USD", 8000000, 8000000, domain.PeriodYear},
		{"US$ 5k-7k/month", "USD", 500000, 700000, domain.PeriodMonth},
		{"$ 120,000 annually", "USD", 12000000, 12000000, domain.PeriodYear},
		{"$50 per hour", "USD", 5000, 5000, domain.PeriodHour},
		{"$50.50/hr", "USD", 5050, 5050, domain.PeriodHour},
		{"€ 4.500 por m\xc3\xaas", "EUR", 450000, 450000, domain.PeriodMonth},
		{"€4,500.75 monthly", "EUR", 450075, 450075, domain.PeriodMonth},
		{"£ 55k per year", "GBP", 5500000, 5500000, domain.PeriodYear},
		{"GBP 40 - 60 per hour", "GBP", 4000, 6000, domain.PeriodHour},
		{"BRL 15.000 mensal", "BRL", 1500000, 1500000, domain.PeriodMonth},
		{"brl 15000", "BRL", 1500000, 1500000, domain.PeriodMonth},
		{"R$ 120 por hora", "BRL", 12000, 12000, domain.PeriodHour},
		{"R$ 80/h", "BRL", 8000, 8000, domain.PeriodHour},
		{"R$ 8k a 10k", "BRL", 800000, 1000000, domain.PeriodMonth},
		{"R$ 8 mil a 10 mil", "BRL", 800000, 1000000, domain.PeriodMonth},
		{"R$ 5-7k", "BRL", 500000, 700000, domain.PeriodMonth},
		{"USD 5.5k per month", "USD", 550000, 550000, domain.PeriodMonth},
		{"R$ 12.000 por ano", "BRL", 1200000, 1200000, domain.PeriodYear},
		{"R$ 144.000 por ano", "BRL", 14400000, 14400000, domain.PeriodYear},
		{"USD 100k/yr", "USD", 10000000, 10000000, domain.PeriodYear},
		{"EUR 3.000,00 - 4.000,00 / month", "EUR", 300000, 400000, domain.PeriodMonth},
		{"R$ 9.000 at\xc3\xa9 R$ 12.000 por m\xc3\xaas", "BRL", 900000, 1200000, domain.PeriodMonth},
		{"R$ 9.000 \xc3\xa0 12.000 por m\xc3\xaas", "BRL", 900000, 1200000, domain.PeriodMonth},
		{"USD 5k to 7k per month", "USD", 500000, 700000, domain.PeriodMonth},
		{"USD 5,000 to USD 7,000 monthly", "USD", 500000, 700000, domain.PeriodMonth},
		{"Sal\xc3\xa1rio: R$ 6.500 (CLT)", "BRL", 650000, 650000, domain.PeriodMonth},
		{"6.500 BRL por m\xc3\xaas", "BRL", 650000, 650000, domain.PeriodMonth},
		{"5000 USD per month", "USD", 500000, 500000, domain.PeriodMonth},
		{"JPY 500,000 per month", "JPY", 500000, 500000, domain.PeriodMonth},
		{"KWD 1.500 per month", "KWD", 1500000, 1500000, domain.PeriodMonth},
		{"R$ 1.234.567,89 por ano", "BRL", 123456789, 123456789, domain.PeriodYear},
		{"$1,234,567.89 yearly", "USD", 123456789, 123456789, domain.PeriodYear},
		{"R$ 0,50 por hora", "BRL", 50, 50, domain.PeriodHour},
		{"USD 80,000–100,000 per year", "USD", 8000000, 10000000, domain.PeriodYear},
		{"USD 80,000 — 100,000 per year", "USD", 8000000, 10000000, domain.PeriodYear},
		{"R$ 10 k", "BRL", 1000000, 1000000, domain.PeriodMonth},
		{"R$ 9,5k", "BRL", 950000, 950000, domain.PeriodMonth},
		{"US$ 3.5k a 4.5k por m\xc3\xaas", "USD", 350000, 450000, domain.PeriodMonth},
		{"  R$ 4.500 por mes (negociavel)  ", "BRL", 450000, 450000, domain.PeriodMonth},
	}
}

func TestParseSalaryTable(t *testing.T) {
	cases := salaryCases()
	if len(cases) < 40 {
		t.Fatalf("%d cases, want at least 40", len(cases))
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			salary, ok := app.ParseSalary(c.text)
			if !ok {
				t.Fatalf("ParseSalary(%q) found no salary", c.text)
			}
			if got := salary.Min().Currency().Code(); got != c.currency {
				t.Errorf("currency %q, want %q", got, c.currency)
			}
			if got := salary.Min().Amount(); got != c.lower {
				t.Errorf("min %d, want %d", got, c.lower)
			}
			if got := salary.Max().Amount(); got != c.upper {
				t.Errorf("max %d, want %d", got, c.upper)
			}
			if got := salary.Period(); got != c.period {
				t.Errorf("period %q, want %q", got, c.period)
			}
		})
	}
}

func TestParseSalaryFindsNoSalary(t *testing.T) {
	texts := []string{
		"",
		"   ",
		"a combinar",
		"competitive",
		"Negotiable",
		"R$ a combinar",
		"R$",
		"9.000",
		"10 anos de experi\xc3\xaancia",
		"USD 12.000 a 9.000",
		"JPY 1,5 per month",
		"R$ 99999999999999 por m\xc3\xaas",
	}
	for _, text := range texts {
		t.Run(text, func(t *testing.T) {
			salary, ok := app.ParseSalary(text)
			if ok {
				t.Fatalf("ParseSalary(%q) = %v, want no salary", text, salary)
			}
			if salary != (domain.Salary{}) {
				t.Fatalf("ParseSalary(%q) returned a non-zero salary with ok false", text)
			}
		})
	}
}
