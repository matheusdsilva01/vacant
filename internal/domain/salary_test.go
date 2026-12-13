package domain_test

import (
	"errors"
	"reflect"
	"testing"

	"vacant/internal/domain"
)

func mustCurrency(t *testing.T, code string) domain.Currency {
	t.Helper()
	c, err := domain.NewCurrency(code)
	if err != nil {
		t.Fatalf("NewCurrency(%q): %v", code, err)
	}
	return c
}

func TestNewCurrency(t *testing.T) {
	tests := []struct {
		code     string
		exponent int
		reason   domain.RejectionReason
	}{
		{code: "BRL", exponent: 2},
		{code: "USD", exponent: 2},
		{code: "JPY", exponent: 0},
		{code: "KWD", exponent: 3},
		{code: "CLF", exponent: 4},
		{code: "", reason: domain.ReasonSalaryCurrencyMissing},
		{code: "XXX", reason: domain.ReasonSalaryCurrencyUnknown},
		{code: "XAU", reason: domain.ReasonSalaryCurrencyUnknown},
		{code: "brl", reason: domain.ReasonSalaryCurrencyUnknown},
		{code: "ZZZ", reason: domain.ReasonSalaryCurrencyUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			c, err := domain.NewCurrency(tt.code)
			if tt.reason != "" {
				assertReason(t, err, tt.reason)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if c.Code() != tt.code || c.Exponent() != tt.exponent {
				t.Fatalf("got %s/%d, want %s/%d", c.Code(), c.Exponent(), tt.code, tt.exponent)
			}
		})
	}
}

func TestNewMoney(t *testing.T) {
	brl := mustCurrency(t, "BRL")
	tests := []struct {
		name     string
		amount   int64
		currency domain.Currency
		reason   domain.RejectionReason
	}{
		{name: "positive", amount: 900000, currency: brl},
		{name: "zero", amount: 0, currency: brl},
		{name: "negative", amount: -1, currency: brl, reason: domain.ReasonSalaryAmountNegative},
		{name: "missing currency", amount: 100, reason: domain.ReasonSalaryCurrencyMissing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := domain.NewMoney(tt.amount, tt.currency)
			if tt.reason != "" {
				assertReason(t, err, tt.reason)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if m.Amount() != tt.amount || m.Currency() != tt.currency {
				t.Fatalf("got %d %s", m.Amount(), m.Currency().Code())
			}
		})
	}
}

func TestParsePeriod(t *testing.T) {
	for _, p := range []domain.Period{domain.PeriodHour, domain.PeriodMonth, domain.PeriodYear} {
		got, err := domain.ParsePeriod(string(p))
		if err != nil || got != p {
			t.Fatalf("ParsePeriod(%q) = %q, %v", p, got, err)
		}
	}
	got, err := domain.ParsePeriod("week")
	if got != "" || !errors.Is(err, domain.ErrUnknownCatalogValue) {
		t.Fatalf("got %q, %v, want ErrUnknownCatalogValue", got, err)
	}
}

func TestNewSalary(t *testing.T) {
	brl := mustCurrency(t, "BRL")
	usd := mustCurrency(t, "USD")
	money := func(amount int64, c domain.Currency) domain.Money {
		m, err := domain.NewMoney(amount, c)
		if err != nil {
			t.Fatalf("NewMoney: %v", err)
		}
		return m
	}
	tests := []struct {
		name   string
		min    domain.Money
		max    domain.Money
		period domain.Period
		fixed  bool
		reason domain.RejectionReason
	}{
		{name: "range BRL per month", min: money(900000, brl), max: money(1200000, brl), period: domain.PeriodMonth},
		{name: "fixed", min: money(500000, usd), max: money(500000, usd), period: domain.PeriodYear, fixed: true},
		{name: "min above max", min: money(1200000, brl), max: money(900000, brl), period: domain.PeriodMonth, reason: domain.ReasonSalaryRangeInvalid},
		{name: "currencies differ", min: money(1, brl), max: money(2, usd), period: domain.PeriodHour, reason: domain.ReasonSalaryRangeInvalid},
		{name: "missing currency", min: domain.Money{}, max: domain.Money{}, period: domain.PeriodMonth, reason: domain.ReasonSalaryCurrencyMissing},
		{name: "missing period", min: money(1, brl), max: money(2, brl), reason: domain.ReasonSalaryPeriodMissing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := domain.NewSalary(tt.min, tt.max, tt.period)
			if tt.reason != "" {
				assertReason(t, err, tt.reason)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if s.Min() != tt.min || s.Max() != tt.max || s.Period() != tt.period || s.IsFixed() != tt.fixed {
				t.Fatalf("got %+v", s)
			}
		})
	}
}

func TestNewSalaryChecksThePeriod(t *testing.T) {
	brl := mustCurrency(t, "BRL")
	lower, err := domain.NewMoney(900000, brl)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	upper, err := domain.NewMoney(1200000, brl)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	tests := []struct {
		name   string
		period domain.Period
		reason domain.RejectionReason
	}{
		{"hour", domain.PeriodHour, ""},
		{"month", domain.PeriodMonth, ""},
		{"year", domain.PeriodYear, ""},
		{"empty", "", domain.ReasonSalaryPeriodMissing},
		{"week", domain.Period("week"), domain.ReasonSalaryPeriodUnknown},
		{"day", domain.Period("day"), domain.ReasonSalaryPeriodUnknown},
		{"upper case", domain.Period("Month"), domain.ReasonSalaryPeriodUnknown},
		{"surrounding space", domain.Period(" month"), domain.ReasonSalaryPeriodUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := domain.NewSalary(lower, upper, tt.period)
			if tt.reason != "" {
				assertReason(t, err, tt.reason)
				if s != (domain.Salary{}) {
					t.Fatalf("got %+v, want the zero salary", s)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewSalary: %v", err)
			}
			if s.Period() != tt.period {
				t.Fatalf("Period = %q, want %q", s.Period(), tt.period)
			}
		})
	}
}

func TestNewFixedSalaryChecksThePeriod(t *testing.T) {
	brl := mustCurrency(t, "BRL")
	amount, err := domain.NewMoney(700000, brl)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	s, err := domain.NewFixedSalary(amount, domain.Period("week"))
	assertReason(t, err, domain.ReasonSalaryPeriodUnknown)
	if s != (domain.Salary{}) {
		t.Fatalf("got %+v, want the zero salary", s)
	}
}

func TestNewFixedSalary(t *testing.T) {
	brl := mustCurrency(t, "BRL")
	m, err := domain.NewMoney(700000, brl)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	s, err := domain.NewFixedSalary(m, domain.PeriodMonth)
	if err != nil || !s.IsFixed() || s.Min() != m || s.Max() != m {
		t.Fatalf("got %+v, %v", s, err)
	}
	noPeriod, err := domain.NewFixedSalary(m, "")
	if noPeriod != (domain.Salary{}) {
		t.Fatalf("got %+v, want the zero salary", noPeriod)
	}
	assertReason(t, err, domain.ReasonSalaryPeriodMissing)
}

func salaryMoney(t *testing.T, currency string, amount int64) domain.Money {
	t.Helper()
	m, err := domain.NewMoney(amount, mustCurrency(t, currency))
	if err != nil {
		t.Fatalf("NewMoney(%d %s): %v", amount, currency, err)
	}
	return m
}

func TestSalaryKinds(t *testing.T) {
	if got := names(domain.SalaryKinds()); !reflect.DeepEqual(got, []string{"fixed", "range", "none"}) {
		t.Fatalf("SalaryKinds = %v, want fixed, range, none", got)
	}
}

func TestSalaryKindIsComputedFromTheSalary(t *testing.T) {
	usd := func(amount int64) domain.Money { return salaryMoney(t, "USD", amount) }
	fixed, err := domain.NewFixedSalary(usd(8000), domain.PeriodHour)
	if err != nil {
		t.Fatalf("NewFixedSalary: %v", err)
	}
	span, err := domain.NewSalary(usd(900000), usd(1200000), domain.PeriodMonth)
	if err != nil {
		t.Fatalf("NewSalary: %v", err)
	}
	sameBounds, err := domain.NewSalary(usd(5000), usd(5000), domain.PeriodYear)
	if err != nil {
		t.Fatalf("NewSalary: %v", err)
	}
	tests := []struct {
		name   string
		salary domain.Salary
		want   domain.SalaryKind
	}{
		{"one amount", fixed, domain.SalaryFixed},
		{"a range", span, domain.SalaryRange},
		{"a range with equal bounds", sameBounds, domain.SalaryFixed},
		{"no salary", domain.Salary{}, domain.SalaryNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.salary.Kind(); got != tt.want {
				t.Fatalf("Kind = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewOptionalSalaryKeepsAFigureThatHasACurrencyAndAPeriod(t *testing.T) {
	brl := func(amount int64) domain.Money { return salaryMoney(t, "BRL", amount) }
	s, err := domain.NewOptionalSalary(brl(900000), brl(1200000), domain.PeriodMonth)
	if err != nil || s.Kind() != domain.SalaryRange || s.Min() != brl(900000) || s.Max() != brl(1200000) {
		t.Fatalf("got %+v, %v, want the range kept", s, err)
	}
	s, err = domain.NewOptionalSalary(brl(700000), brl(700000), domain.PeriodMonth)
	if err != nil || s.Kind() != domain.SalaryFixed {
		t.Fatalf("got %+v, %v, want a fixed salary", s, err)
	}
}

func TestNewOptionalSalaryTreatsAFigureWithoutCurrencyOrPeriodAsNone(t *testing.T) {
	usd := salaryMoney(t, "USD", 12000000)
	tests := []struct {
		name   string
		lower  domain.Money
		upper  domain.Money
		period domain.Period
	}{
		{"no currency", domain.Money{}, domain.Money{}, domain.PeriodMonth},
		{"no currency on the upper bound", usd, domain.Money{}, domain.PeriodMonth},
		{"no period", usd, usd, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := domain.NewOptionalSalary(tt.lower, tt.upper, tt.period)
			if err != nil {
				t.Fatalf("error = %v, want none", err)
			}
			if s != (domain.Salary{}) || s.Kind() != domain.SalaryNone {
				t.Fatalf("got %+v, want no salary and no figure kept", s)
			}
		})
	}
}

func TestNewOptionalSalaryStillRejectsAnInvalidFigure(t *testing.T) {
	usd := func(amount int64) domain.Money { return salaryMoney(t, "USD", amount) }
	eur := salaryMoney(t, "EUR", 100)
	tests := []struct {
		name   string
		lower  domain.Money
		upper  domain.Money
		period domain.Period
		reason domain.RejectionReason
	}{
		{"unknown period", usd(100), usd(200), "week", domain.ReasonSalaryPeriodUnknown},
		{"minimum above maximum", usd(300), usd(200), domain.PeriodMonth, domain.ReasonSalaryRangeInvalid},
		{"two currencies", usd(100), eur, domain.PeriodMonth, domain.ReasonSalaryRangeInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := domain.NewOptionalSalary(tt.lower, tt.upper, tt.period)
			if s != (domain.Salary{}) {
				t.Fatalf("got %+v, want the zero salary", s)
			}
			assertReason(t, err, tt.reason)
		})
	}
}

func TestMoneyAndSalaryHaveNoFloat(t *testing.T) {
	var check func(reflect.Type)
	check = func(typ reflect.Type) {
		switch typ.Kind() {
		case reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
			t.Fatalf("floating-point type %s found", typ)
		case reflect.Struct:
			for i := range typ.NumField() {
				check(typ.Field(i).Type)
			}
		case reflect.Slice, reflect.Array, reflect.Pointer:
			check(typ.Elem())
		case reflect.Map:
			check(typ.Key())
			check(typ.Elem())
		}
	}
	for _, v := range []any{domain.Currency{}, domain.Money{}, domain.Salary{}} {
		check(reflect.TypeOf(v))
	}
}

func assertReason(t *testing.T, err error, reason domain.RejectionReason) {
	t.Helper()
	var se *domain.SalaryError
	if !errors.As(err, &se) {
		t.Fatalf("got %v, want *SalaryError", err)
	}
	if se.Reason != reason {
		t.Fatalf("reason = %q, want %q", se.Reason, reason)
	}
	if !errors.Is(err, domain.ErrInvalidSalary) {
		t.Fatalf("%v does not match ErrInvalidSalary", err)
	}
}
