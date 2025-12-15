package calculator

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

var (
	ErrDivisionByZero = errors.New("division by zero")
	ErrOverflow       = errors.New("overflow")
)

// Number represents either an integer or floating point value
type Number struct {
	intValue   int64
	floatValue float64
	isInteger  bool
}

// NewInteger creates a Number from an integer
func NewInteger(i int64) Number {
	return Number{intValue: i, isInteger: true}
}

// NewFloat creates a Number from a float
func NewFloat(f float64) Number {
	return Number{floatValue: f, isInteger: false}
}

// AsFloat returns the number as a float64
func (n Number) AsFloat() float64 {
	if n.isInteger {
		return float64(n.intValue)
	}
	return n.floatValue
}

// AsInt returns the number as int64 (only valid if IsInteger is true)
func (n Number) AsInt() int64 {
	return n.intValue
}

// IsInteger returns true if this number is an integer
func (n Number) IsInteger() bool {
	return n.isInteger
}

type Operation int

const (
	OpNone Operation = iota
	OpAdd
	OpSubtract
	OpMultiply
	OpDivide
	OpIntegerDivide
)

func Add(a, b Number) (Number, error) {
	// If both are integers, do integer arithmetic
	if a.IsInteger() && b.IsInteger() {
		aInt, bInt := a.AsInt(), b.AsInt()

		// Check for overflow
		if (bInt > 0 && aInt > math.MaxInt64-bInt) || (bInt < 0 && aInt < math.MinInt64-bInt) {
			return Number{}, ErrOverflow
		}

		return NewInteger(aInt + bInt), nil
	}

	// Float arithmetic
	result := a.AsFloat() + b.AsFloat()
	if math.IsInf(result, 0) {
		return Number{}, ErrOverflow
	}
	return NewFloat(result), nil
}

func Subtract(a, b Number) (Number, error) {
	// If both are integers, do integer arithmetic
	if a.IsInteger() && b.IsInteger() {
		aInt, bInt := a.AsInt(), b.AsInt()

		// Check for overflow
		if (bInt < 0 && aInt > math.MaxInt64+bInt) || (bInt > 0 && aInt < math.MinInt64+bInt) {
			return Number{}, ErrOverflow
		}

		return NewInteger(aInt - bInt), nil
	}

	// Float arithmetic
	result := a.AsFloat() - b.AsFloat()
	if math.IsInf(result, 0) {
		return Number{}, ErrOverflow
	}
	return NewFloat(result), nil
}

func Multiply(a, b Number) (Number, error) {
	// If both are integers, do integer arithmetic
	if a.IsInteger() && b.IsInteger() {
		aInt, bInt := a.AsInt(), b.AsInt()

		// Check for overflow
		if aInt > 0 && bInt > 0 && aInt > math.MaxInt64/bInt {
			return Number{}, ErrOverflow
		}
		if aInt > 0 && bInt < 0 && bInt < math.MinInt64/aInt {
			return Number{}, ErrOverflow
		}
		if aInt < 0 && bInt > 0 && aInt < math.MinInt64/bInt {
			return Number{}, ErrOverflow
		}
		if aInt < 0 && bInt < 0 && aInt < math.MaxInt64/bInt {
			return Number{}, ErrOverflow
		}

		return NewInteger(aInt * bInt), nil
	}

	// Float arithmetic
	result := a.AsFloat() * b.AsFloat()
	if math.IsInf(result, 0) {
		return Number{}, ErrOverflow
	}
	return NewFloat(result), nil
}

func Divide(a, b Number) (Number, error) {
	if (b.IsInteger() && b.AsInt() == 0) || (!b.IsInteger() && b.AsFloat() == 0) {
		return Number{}, ErrDivisionByZero
	}

	// Division always returns float
	result := a.AsFloat() / b.AsFloat()
	if math.IsInf(result, 0) {
		return Number{}, ErrOverflow
	}
	return NewFloat(result), nil
}

func IntegerDivide(a, b Number) (Number, error) {
	if (b.IsInteger() && b.AsInt() == 0) || (!b.IsInteger() && b.AsFloat() == 0) {
		return Number{}, ErrDivisionByZero
	}

	// Integer division returns integer
	aInt := int64(a.AsFloat())
	bInt := int64(b.AsFloat())
	return NewInteger(aInt / bInt), nil
}

func ParseNumber(s string) (Number, error) {
	// Strip commas before parsing
	s = strings.ReplaceAll(s, ",", "")

	// Check if the string contains a decimal point or uses scientific notation
	hasDecimal := strings.Contains(s, ".") || strings.ContainsAny(s, "eE")

	if !hasDecimal {
		// Try to parse as integer
		i, err := strconv.ParseInt(s, 10, 64)
		if err == nil {
			return NewInteger(i), nil
		}
		// If integer parse fails (too large), fall through to float
	}

	// Parse as float
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return Number{}, err
	}
	return NewFloat(f), nil
}
