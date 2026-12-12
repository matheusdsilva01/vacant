package app

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"vacant/internal/domain"
)

const maxSalaryDigits = 10

type salaryNumber struct {
	text  string
	kilo  bool
	start int
	end   int
}

type currencySymbol struct {
	symbol string
	code   string
}

func currencySymbols() []currencySymbol {
	return []currencySymbol{
		{"r$", "BRL"},
		{"us$", "USD"},
		{"$", "USD"},
		{"€", "EUR"},
		{"£", "GBP"},
	}
}

func ParseSalary(text string) (domain.Salary, bool) {
	lowered := strings.ToLower(strings.TrimSpace(text))
	first, ok := scanSalaryNumber(lowered, 0)
	if !ok {
		return domain.Salary{}, false
	}
	last, isRange := scanSalaryRangeEnd(lowered, first)
	if !isRange {
		last = first
	}
	currency, ok := findSalaryCurrency(lowered[:first.start], lowered[last.end:])
	if !ok {
		return domain.Salary{}, false
	}
	if isRange && last.kilo && !first.kilo && isShortWholeNumber(first.text) {
		first.kilo = true
	}
	lower, ok := salaryMoney(first, currency)
	if !ok {
		return domain.Salary{}, false
	}
	upper := lower
	if isRange {
		if upper, ok = salaryMoney(last, currency); !ok {
			return domain.Salary{}, false
		}
	}
	salary, err := domain.NewSalary(lower, upper, findSalaryPeriod(lowered))
	return salary, err == nil
}

func isNotLetter(r rune) bool { return !unicode.IsLetter(r) }

func isASCIIDigit(r rune) bool { return r >= '0' && r <= '9' }

func isShortWholeNumber(text string) bool {
	return len(text) <= 3 && strings.IndexFunc(text, func(r rune) bool { return !isASCIIDigit(r) }) < 0
}

func scanSalaryNumber(s string, from int) (salaryNumber, bool) {
	offset := strings.IndexFunc(s[from:], isASCIIDigit)
	if offset < 0 {
		return salaryNumber{}, false
	}
	start := from + offset
	end := start
	for end < len(s) && (isASCIIDigit(rune(s[end])) || s[end] == '.' || s[end] == ',') {
		end++
	}
	text := strings.TrimRight(s[start:end], ".,")
	kilo, suffixEnd := scanKiloSuffix(s, start+len(text))
	return salaryNumber{text: text, kilo: kilo, start: start, end: suffixEnd}, true
}

func scanKiloSuffix(s string, end int) (bool, int) {
	rest := strings.TrimLeftFunc(s[end:], unicode.IsSpace)
	skipped := len(s[end:]) - len(rest)
	for _, word := range []string{"k", "mil"} {
		if startsWithWord(rest, word) {
			return true, end + skipped + len(word)
		}
	}
	return false, end
}

func startsWithWord(s, word string) bool {
	if !strings.HasPrefix(s, word) {
		return false
	}
	return strings.IndexFunc(s[len(word):], unicode.IsLetter) != 0
}

func scanSalaryRangeEnd(s string, first salaryNumber) (salaryNumber, bool) {
	second, ok := scanSalaryNumber(s, first.end)
	if !ok || !isSalaryRangeGap(s[first.end:second.start]) {
		return salaryNumber{}, false
	}
	return second, true
}

func isSalaryRangeGap(gap string) bool {
	if token, ok := currencyPrefix(gap); ok {
		gap = token.rest
	}
	if token, ok := currencySuffix(gap); ok {
		gap = token.rest
	}
	switch strings.TrimSpace(gap) {
	case "a", "\xc3\xa0", "at\xc3\xa9", "to", "and", "e", "-", "–", "—":
		return true
	}
	return false
}

func findSalaryCurrency(before, after string) (domain.Currency, bool) {
	if token, ok := currencySuffix(before); ok {
		return token.currency, true
	}
	token, ok := currencyPrefix(after)
	return token.currency, ok
}

type currencyToken struct {
	currency domain.Currency
	rest     string
}

func currencyPrefix(s string) (currencyToken, bool) {
	trimmed := strings.TrimLeftFunc(s, unicode.IsSpace)
	for _, entry := range currencySymbols() {
		if strings.HasPrefix(trimmed, entry.symbol) {
			return newSymbolToken(entry, trimmed[len(entry.symbol):])
		}
	}
	word := trimmed
	if end := strings.IndexFunc(trimmed, isNotLetter); end >= 0 {
		word = trimmed[:end]
	}
	currency, ok := currencyFromWord(word)
	return currencyToken{currency: currency, rest: trimmed[len(word):]}, ok
}

func currencySuffix(s string) (currencyToken, bool) {
	trimmed := strings.TrimRightFunc(s, unicode.IsSpace)
	for _, entry := range currencySymbols() {
		if strings.HasSuffix(trimmed, entry.symbol) {
			return newSymbolToken(entry, trimmed[:len(trimmed)-len(entry.symbol)])
		}
	}
	wordStart := len(strings.TrimRightFunc(trimmed, unicode.IsLetter))
	currency, ok := currencyFromWord(trimmed[wordStart:])
	return currencyToken{currency: currency, rest: trimmed[:wordStart]}, ok
}

func newSymbolToken(entry currencySymbol, rest string) (currencyToken, bool) {
	currency, err := domain.NewCurrency(entry.code)
	return currencyToken{currency: currency, rest: rest}, err == nil
}

func currencyFromWord(word string) (domain.Currency, bool) {
	if utf8.RuneCountInString(word) != 3 {
		return domain.Currency{}, false
	}
	currency, err := domain.NewCurrency(strings.ToUpper(word))
	return currency, err == nil
}

func findSalaryPeriod(s string) domain.Period {
	for _, word := range strings.FieldsFunc(s, isNotLetter) {
		if period, ok := salaryPeriodWord(word); ok {
			return period
		}
	}
	return domain.PeriodMonth
}

func salaryPeriodWord(word string) (domain.Period, bool) {
	switch word {
	case "h", "hr", "hora", "horas", "hour", "hours", "hourly", "horario":
		return domain.PeriodHour, true
	case "mo", "mes", "m\xc3\xaas", "meses", "month", "months", "monthly", "mensal":
		return domain.PeriodMonth, true
	case "yr", "ano", "anos", "year", "years", "yearly", "annual", "annually":
		return domain.PeriodYear, true
	}
	return "", false
}

func salaryMoney(number salaryNumber, currency domain.Currency) (domain.Money, bool) {
	amount, ok := salaryMinorUnits(number, currency.Exponent())
	if !ok {
		return domain.Money{}, false
	}
	money, err := domain.NewMoney(amount, currency)
	return money, err == nil
}

func salaryMinorUnits(number salaryNumber, exponent int) (int64, bool) {
	whole, fraction, ok := splitSalaryDecimal(number.text, number.kilo)
	if !ok || len(whole+fraction) > maxSalaryDigits {
		return 0, false
	}
	value, err := strconv.ParseInt(whole+fraction, 10, 64)
	if err != nil {
		return 0, false
	}
	scale := len(fraction)
	if number.kilo {
		scale -= 3
	}
	return shiftDecimal(value, exponent-scale)
}

func shiftDecimal(value int64, shift int) (int64, bool) {
	for ; shift > 0; shift-- {
		value *= 10
	}
	for ; shift < 0; shift++ {
		if value%10 != 0 {
			return 0, false
		}
		value /= 10
	}
	return value, true
}

func splitSalaryDecimal(text string, kilo bool) (string, string, bool) {
	whole, fraction := text, ""
	if at := decimalSeparatorIndex(text, kilo); at >= 0 {
		whole, fraction = text[:at], text[at+1:]
	}
	if strings.Contains(whole, ".") && strings.Contains(whole, ",") {
		return "", "", false
	}
	whole = strings.NewReplacer(".", "", ",", "").Replace(whole)
	if whole == "" || strings.ContainsAny(fraction, ".,") {
		return "", "", false
	}
	return whole, fraction, true
}

func decimalSeparatorIndex(text string, kilo bool) int {
	last := strings.LastIndexAny(text, ".,")
	if last < 0 {
		return -1
	}
	if strings.Contains(text, ".") && strings.Contains(text, ",") {
		return last
	}
	if strings.Count(text, text[last:last+1]) > 1 {
		return -1
	}
	if !kilo && len(text)-last-1 == 3 {
		return -1
	}
	return last
}
