// Copyright (c) 2020 Bojan Zivanovic and contributors
// SPDX-License-Identifier: MIT

package currency

import (
	"database/sql/driver"
	"math/big"

	"github.com/cockroachdb/apd/v3"
)

// RoundingMode determines how the amount will be rounded.
type RoundingMode uint8

const (
	// RoundHalfUp rounds up if the next digit is >= 5.
	RoundHalfUp RoundingMode = iota
	// RoundHalfDown rounds up if the next digit is > 5.
	RoundHalfDown
	// RoundUp rounds away from 0.
	RoundUp
	// RoundDown rounds towards 0, truncating extra digits.
	RoundDown
	// RoundHalfEven rounds up if the next digit is > 5. If the next digit is equal
	// to 5, it rounds to the nearest even decimal. Also called bankers' rounding.
	RoundHalfEven
)

// InvalidNumberError is returned when a numeric string can't be converted to a decimal.
type InvalidNumberError struct {
	Number string
}

func (e InvalidNumberError) Error() string { _ = "STUB: not implemented"; return "" }

// InvalidCurrencyCodeError is returned when a currency code is invalid or unrecognized.
type InvalidCurrencyCodeError struct {
	CurrencyCode string
}

func (e InvalidCurrencyCodeError) Error() string { _ = "STUB: not implemented"; return "" }

// MismatchError is returned when two amounts have mismatched currency codes.
type MismatchError struct {
	A Amount
	B Amount
}

func (e MismatchError) Error() string { _ = "STUB: not implemented"; return "" }

// Amount stores a decimal number with its currency code.
type Amount struct {
	number       apd.Decimal
	currencyCode string
}

// NewAmount creates a new Amount from a numeric string and a currency code.
func NewAmount(n, currencyCode string) (Amount, error) {
	_ = "STUB: not implemented"
	return *new(Amount), nil
}

// NewAmountFromBigInt creates a new Amount from a big.Int and a currency code.
func NewAmountFromBigInt(n *big.Int, currencyCode string) (Amount, error) {
	_ = "STUB: not implemented"
	return *new(Amount), nil
}

// NewAmountFromInt64 creates a new Amount from an int64 and a currency code.
func NewAmountFromInt64(n int64, currencyCode string) (Amount, error) {
	_ = "STUB: not implemented"
	return *new(Amount), nil
}

// Number returns the number as a numeric string.
func (a Amount) Number() string { _ = "STUB: not implemented"; return "" }

// CurrencyCode returns the currency code.
func (a Amount) CurrencyCode() string { _ = "STUB: not implemented"; return "" }

// String returns the string representation of a.
func (a Amount) String() string { _ = "STUB: not implemented"; return "" }

// BigInt returns a in minor units, as a big.Int.
func (a Amount) BigInt() *big.Int { _ = "STUB: not implemented"; return nil }

// The coefficient is always positive, apd stores the sign separately.

// Int64 returns a in minor units, as an int64.
// If a cannot be represented in an int64, an error is returned.
func (a Amount) Int64() (int64, error) { _ = "STUB: not implemented"; return 0, nil }

// Convert converts a to a different currency.
func (a Amount) Convert(currencyCode, rate string) (Amount, error) {
	_ = "STUB: not implemented"
	return *new(Amount), nil
}

// Add adds a and b together and returns the result.
func (a Amount) Add(b Amount) (Amount, error) { _ = "STUB: not implemented"; return *new(Amount), nil }

// Sub subtracts b from a and returns the result.
func (a Amount) Sub(b Amount) (Amount, error) { _ = "STUB: not implemented"; return *new(Amount), nil }

// 0-b == -b

// Mul multiplies a by n and returns the result.
func (a Amount) Mul(n string) (Amount, error) { _ = "STUB: not implemented"; return *new(Amount), nil }

// Div divides a by n and returns the result.
func (a Amount) Div(n string) (Amount, error) { _ = "STUB: not implemented"; return *new(Amount), nil }

// Round is a shortcut for RoundTo(currency.DefaultDigits, currency.RoundHalfUp).
func (a Amount) Round() Amount { _ = "STUB: not implemented"; return *new(Amount) }

// RoundTo rounds a to the given number of fraction digits.
func (a Amount) RoundTo(digits uint8, mode RoundingMode) Amount {
	_ = "STUB: not implemented"
	return *new(Amount)
}

// Cmp compares a and b and returns:
//
//	-1 if a <  b
//	0 if a == b
//	+1 if a >  b
func (a Amount) Cmp(b Amount) (int, error) { _ = "STUB: not implemented"; return 0, nil }

// Equal returns whether a and b are equal.
func (a Amount) Equal(b Amount) bool { _ = "STUB: not implemented"; return false }

// IsPositive returns whether a is positive.
func (a Amount) IsPositive() bool { _ = "STUB: not implemented"; return false }

// IsNegative returns whether a is negative.
func (a Amount) IsNegative() bool { _ = "STUB: not implemented"; return false }

// IsZero returns whether a is zero.
func (a Amount) IsZero() bool { _ = "STUB: not implemented"; return false }

// MarshalBinary implements the encoding.BinaryMarshaler interface.
func (a Amount) MarshalBinary() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface.
func (a *Amount) UnmarshalBinary(data []byte) error { _ = "STUB: not implemented"; return nil }

// MarshalJSON implements the json.Marshaler interface.
func (a Amount) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// UnmarshalJSON implements the json.Unmarshaler interface.
func (a *Amount) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

// Value implements the database/driver.Valuer interface.
//
// Allows storing amounts in a PostgreSQL composite type.
func (a Amount) Value() (driver.Value, error) {
	_ = "STUB: not implemented"
	return *new(driver.Value), nil
}

// Scan implements the database/sql.Scanner interface.
//
// Allows scanning amounts from a PostgreSQL composite type.
func (a *Amount) Scan(src any) error {
	_ = "STUB: not implemented"
	// Wire format: "(9.99,USD)".
	return nil
}

// Allow the zero value (number=0, currencyCode is empty).
// An empty currencyCode consists of 3 spaces when stored in a char(3).

var (
	decimalContextPrecision19 = apd.BaseContext.WithPrecision(19)
	decimalContextPrecision39 = apd.BaseContext.WithPrecision(39)

	roundersByMode = map[RoundingMode]apd.Rounder{
		RoundHalfDown: apd.RoundHalfDown,
		RoundUp:       apd.RoundUp,
		RoundDown:     apd.RoundDown,
		RoundHalfEven: apd.RoundHalfEven,
	}
)

// decimalContext returns the decimal context to use for a calculation.
// The returned context is not safe for concurrent modification.
func decimalContext(decimals ...*apd.Decimal) *apd.Context {
	_ = "STUB: not implemented"
	// Choose between decimal64 (19 digits) and decimal128 (39 digits)
	// based on operand size (> int32), for increased performance.
	return nil
}

// roundingContext returns the decimal context to use for rounding.
// It optimizes for the most common RoundHalfUp mode by returning a preallocated global context for it.
func roundingContext(decimal *apd.Decimal, mode RoundingMode) *apd.Context {
	_ = "STUB: not implemented"
	return nil
}
