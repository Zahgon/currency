// Copyright (c) 2020 Bojan Zivanovic and contributors
// SPDX-License-Identifier: MIT

package currency

// Locale represents a Unicode locale identifier.
type Locale struct {
	Language  string
	Script    string
	Territory string
}

// NewLocale creates a new Locale from its string representation.
func NewLocale(id string) Locale {
	_ = "STUB: not implemented"
	// Normalize the ID ("SR_rs_LATN" => "sr-Latn-RS").
	return *new(Locale)
}

// Uppercase the first letter in a UTF8-safe manner.

// String returns the string representation of l.
func (l Locale) String() string { _ = "STUB: not implemented"; return "" }

// MarshalText implements the encoding.TextMarshaler interface.
func (l Locale) MarshalText() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// UnmarshalText implements the encoding.TextUnmarshaler interface.
func (l *Locale) UnmarshalText(b []byte) error { _ = "STUB: not implemented"; return nil }

// IsEmpty returns whether l is empty.
func (l Locale) IsEmpty() bool { _ = "STUB: not implemented"; return false }

// GetParent returns the parent locale for l.
//
//	Order:
//	1. Language - Script - Territory (e.g. "sr-Cyrl-RS")
//	2. Language - Script (e.g. "sr-Cyrl")
//	3. Language (e.g. "sr")
//	4. English ("en")
//	5. Empty locale ("")
//
// Note that according to CLDR rules, certain locales have special parents.
// For example, the parent for "es-AR" is "es-419", and for "sr-Latn" it is "en".
func (l Locale) GetParent() Locale { _ = "STUB: not implemented"; return *new(Locale) }
