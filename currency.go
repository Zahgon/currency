// Copyright (c) 2020 Bojan Zivanovic and contributors
// SPDX-License-Identifier: MIT

// Package currency handles currency amounts, provides currency information and formatting.
package currency

// DefaultDigits is a placeholder for each currency's number of fraction digits.
const DefaultDigits uint8 = 255

// ForCountryCode returns the currency code for a country code.
func ForCountryCode(countryCode string) (currencyCode string, ok bool) {
	_ = "STUB: not implemented"
	return "", false
}

// GetCurrencyCodes returns all known currency codes.
func GetCurrencyCodes() []string { _ = "STUB: not implemented"; return nil }

// IsValid checks whether a currency code is valid.
//
// An empty currency code is considered valid.
func IsValid(currencyCode string) bool { _ = "STUB: not implemented"; return false }

// GetNumericCode returns the numeric code for a currency code.
func GetNumericCode(currencyCode string) (numericCode string, ok bool) {
	_ = "STUB: not implemented"
	return "", false
}

// GetDigits returns the number of fraction digits for a currency code.
func GetDigits(currencyCode string) (digits uint8, ok bool) {
	_ = "STUB: not implemented"
	return 0, false
}

// GetSymbol returns the symbol for a currency code.
func GetSymbol(currencyCode string, locale Locale) (symbol string, ok bool) {
	_ = "STUB: not implemented"
	return "", false
}

// The "en"/"en-US" symbol is always first.

// getFormat returns the format for a locale.
func getFormat(locale Locale) currencyFormat {
	_ = "STUB: not implemented"
	// CLDR considers "en" and "en-US" to be equivalent.
	// Fall back immediately for better performance
	return *new(currencyFormat)
}

// contains returns whether the sorted slice a contains x.
// The slice must be sorted in ascending order.
func contains(a []string, x string) bool { _ = "STUB: not implemented"; return false }

// Definition contains information for registering a currency.
type Definition struct {
	// NumericCode is a three-digit code such as "999".
	NumericCode string

	// Digits is the number of fraction digits.
	Digits uint8

	// DefaultSymbol is the default symbol, used for all locales.
	//
	// When overriding an existing currency, keep DefaultSymbol
	// empty to retain the built-in locale-specific symbols.
	DefaultSymbol string
}

// Register adds a currency to the internal registry.
//
// This can be a non-ISO currency such as BTC, or an existing
// currency for which we want to override the predefined data.
func Register(currencyCode string, d Definition) { _ = "STUB: not implemented"; return }
