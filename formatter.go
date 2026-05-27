// Copyright (c) 2020 Bojan Zivanovic and contributors
// SPDX-License-Identifier: MIT

package currency

// Display represents the currency display type.
type Display uint8

const (
	// DisplaySymbol shows the currency symbol.
	DisplaySymbol Display = iota
	// DisplayCode shows the currency code.
	DisplayCode
	// DisplayNone shows nothing, hiding the currency.
	DisplayNone
)

var localDigits = map[numberingSystem]string{
	numArab:    "٠١٢٣٤٥٦٧٨٩",
	numArabExt: "۰۱۲۳۴۵۶۷۸۹",
	numBeng:    "০১২৩৪৫৬৭৮৯",
	numDeva:    "०१२३४५६७८९",
	numMymr:    "၀၁၂၃၄၅၆၇၈၉",
}

// Formatter formats and parses currency amounts.
type Formatter struct {
	locale Locale
	format currencyFormat
	// AccountingStyle formats the amount using the accounting style.
	// For example, "-3.00 USD" in the "en" locale is formatted as "($3.00)" instead of "-$3.00".
	// Defaults to false.
	AccountingStyle bool
	// AddPlusSign inserts the plus sign in front of positive amounts.
	// Defaults to false.
	AddPlusSign bool
	// NoGrouping turns off grouping of major digits.
	// Defaults to false.
	NoGrouping bool
	// MinDigits specifies the minimum number of fraction digits.
	// All zeroes past the minimum will be removed (0 => no trailing zeroes).
	// Defaults to currency.DefaultDigits (e.g. 2 for USD, 0 for RSD).
	MinDigits uint8
	// MaxDigits specifies the maximum number of fraction digits.
	// Formatted amounts will be rounded to this number of digits.
	// Defaults to 6, so that most amounts are shown as-is (without rounding).
	MaxDigits uint8
	// RoundingMode specifies how the formatted amount will be rounded.
	// Defaults to currency.RoundHalfUp.
	RoundingMode RoundingMode
	// CurrencyDisplay specifies how the currency will be displayed (symbol/code/none).
	// Defaults to currency.DisplaySymbol.
	CurrencyDisplay Display
	// SymbolMap specifies custom symbols for individual currency codes.
	// For example, "USD": "$" means that the $ symbol will be used even if
	// the current locale's symbol is different ("US$", "$US", etc).
	SymbolMap map[string]string
}

// NewFormatter creates a new formatter for the given locale.
func NewFormatter(locale Locale) *Formatter { _ = "STUB: not implemented"; return nil }

// Locale returns the locale.
func (f *Formatter) Locale() Locale {
	_ = "STUB: not implemented"

	// Format formats a currency amount.
	return *new(Locale)
}

func (f *Formatter) Format(amount Amount) string { _ = "STUB: not implemented"; return "" }

// The minus sign will be provided by the pattern.

// CLDR requires having a space between the letters
// in a currency symbol and adjacent numbers.

// Many patterns have a non-breaking space between
// the number and currency, not needed in this case.

// Parse parses a formatted amount.
func (f *Formatter) Parse(s, currencyCode string) (Amount, error) {
	_ = "STUB: not implemented"
	return *new(Amount), nil
}

// getPattern returns a positive or negative pattern for a currency amount.
func (f *Formatter) getPattern(amount Amount) string { _ = "STUB: not implemented"; return "" }

// usesAccountingPattern returns whether the formatter needs to use the accounting pattern.
func (f *Formatter) usesAccountingPattern() bool { _ = "STUB: not implemented"; return false }

// formatNumber formats the number for display.
func (f *Formatter) formatNumber(amount Amount) string { _ = "STUB: not implemented"; return "" }

// Strip any trailing zeroes.

// Now there are too few digits, re-add trailing zeroes
// until minDigits is reached.

// formatCurrency formats the currency for display.
func (f *Formatter) formatCurrency(currencyCode string) string {
	_ = "STUB: not implemented"
	return ""
}

// groupMajorDigits groups major digits according to the currency format.
func (f *Formatter) groupMajorDigits(majorDigits string) string {
	_ = "STUB: not implemented"
	return ""
}

// Digits are grouped from right to left.
// First the primary group, then the secondary groups.

// Reverse the groups and reconstruct the digits.

// localizeDigits replaces digits with their localized equivalents.
func (f *Formatter) localizeDigits(number string) string { _ = "STUB: not implemented"; return "" }
