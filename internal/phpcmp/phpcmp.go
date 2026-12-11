// Package phpcmp orders strings as PHP 8 does when it compares two of them loosely.
//
// The locale lists are sorted with sort() and thinned with Collection::unique(), which compare
// two strings as PHP's <=> and == do: two numeric strings as numbers, and any other two byte by
// byte. A locale code is never numeric, but an alias is whatever the application configured, so
// "10" and "9" order as ten and nine, and "01" and "1" are one value.
//
// Every rule here was read off the running interpreter, PHP 8.5.12, against the PHP packages this
// module ports; nothing is translated from the interpreter's sources. The tests hold the answers
// PHP gave.
package phpcmp

import (
	"math"
	"strconv"
	"strings"
)

// Compare returns -1, 0 or 1 as PHP's <=> orders a and b.
func Compare(a, b string) int {
	x, aNumeric := readNumeral(a)
	y, bNumeric := readNumeral(b)
	if !aNumeric || !bNumeric {
		return strings.Compare(a, b)
	}
	return compareNumeral(a, x, b, y)
}

// Equal says whether PHP's == holds for a and b.
func Equal(a, b string) bool {
	return Compare(a, b) == 0
}

// Numeral says whether PHP reads s as a number, so that it compares s with another numeric
// string as a number: "01", "1" and "1.0" are numerals, and "1a" and "en" are not.
func Numeral(s string) bool {
	_, ok := readNumeral(s)
	return ok
}

// Sort orders x as PHP's stable sort() does: equal values keep their order.
func Sort(x []string) {
	SortFunc(x, Compare)
}

// SortFunc orders x by cmp, as PHP's stable sort() orders: equal values keep their order.
//
// It is an insertion sort. PHP's comparison is no total order for every set of aliases: "2" and
// "10" compare as numbers and "10" and "1a" as text, so "2" < "10" < "1a" < "2". The sort then
// still ends, and the order is the one defined here: each value moves left past every value it
// is smaller than. The lists are short: at most the locales and the names of the entries of the
// language directory.
func SortFunc[T any](x []T, cmp func(a, b T) int) {
	for sorted := 1; sorted < len(x); sorted++ {
		for at := sorted; at > 0 && cmp(x[at-1], x[at]) > 0; at-- {
			x[at-1], x[at] = x[at], x[at-1]
		}
	}
}

// Unique returns the values of x without a value PHP's Collection::unique() drops: one that is
// loosely equal to any value kept before it. The first of equal values stays, wherever the next
// one is: "01", "1" and "1.0" are one value.
func Unique(x []string) []string {
	kept := x[:0]
	for _, value := range x {
		equals := false
		for _, before := range kept {
			if Equal(before, value) {
				equals = true
				break
			}
		}
		if !equals {
			kept = append(kept, value)
		}
	}
	return kept
}

// PHP reads a numeric string as an integer or as a double, and orders two numeric strings, by
// rules that were read off the running interpreter. The tests hold the answers PHP gave.
//
// A numeric string is blanks, an optional sign, digits with an optional fraction and an optional
// exponent, and blanks. Its value is
//
//   - an integer, when it has neither a fraction nor an exponent and its digits, leading zeros
//     left out, are at most eighteen, or exactly nineteen that sort before "9223372036854775808"
//     as text or equal it under a minus. The nineteen digits are taken together with the rest of
//     the string, blanks at the end included: "-9223372036854775808" is an integer and
//     "-9223372036854775808 " is not.
//   - a double past the range of integers, on the side of its sign, when the digits are nineteen
//     that fail that test, or twenty or more. Twenty are counted before a fraction or an exponent
//     is read, so "20000000000000000000e-18", which is worth 20, is past the top as well.
//   - a double in range, for every other numeric string.
//
// Two numeric strings order as integers when both are integers and otherwise as doubles, with
// three exceptions:
//
//   - a value past the top lies beyond every integer, and one past the bottom below every one;
//   - two values past the range on one side that are equal as doubles order as text;
//   - two values equal as doubles order as text when that double is infinite.
//
// The double has lost what differs in the last two cases.

// numeral is a numeric string as PHP classifies it.
type numeral struct {
	kind   numeralKind
	digits int64   // the value of an integer
	value  float64 // the value of anything else, and of an integer as a double
}

type numeralKind uint8

const (
	integer numeralKind = iota
	inRange
	pastTop
	pastBottom
)

// pastLong is the text nineteen digits are held against: one past PHP's largest integer.
const pastLong = "9223372036854775808"

// readNumeral classifies s as PHP does, and reports false when PHP doesn't read it as a number.
func readNumeral(s string) (n numeral, ok bool) {
	body := s
	for len(body) > 0 && isBlank(body[0]) {
		body = body[1:]
	}
	negative := len(body) > 0 && body[0] == '-'
	if len(body) > 0 && (body[0] == '-' || body[0] == '+') {
		body = body[1:]
	}
	whole := digitCount(body)
	size := whole
	if size < len(body) && body[size] == '.' {
		size++
		size += digitCount(body[size:])
	}
	point := size > whole
	if whole == 0 && (!point || size == whole+1) {
		return n, false // no digit before the point and none after it
	}
	exponent := false
	if size < len(body) && (body[size] == 'e' || body[size] == 'E') {
		after := size + 1
		if after < len(body) && (body[after] == '+' || body[after] == '-') {
			after++
		}
		if count := digitCount(body[after:]); count > 0 {
			exponent = true
			size = after + count
		}
	}
	if blankFree(body[size:]) != "" {
		return n, false // only blanks may follow the number
	}
	// Without its sign the number is a text Go reads too; one too large for a double is an
	// infinity, as in PHP.
	n.value, _ = strconv.ParseFloat(body[:size], 64)
	if negative {
		n.value = -n.value
	}
	digits := body[:whole]
	for len(digits) > 0 && digits[0] == '0' {
		digits = digits[1:]
	}
	if len(digits) >= 20 {
		n.kind = past(negative) // counted before a fraction or an exponent is read
		return n, true
	}
	if point || exponent {
		n.kind = inRange
		return n, true
	}
	n.kind = integer
	if len(digits) == 19 {
		// The digits with the rest of the string, blanks at the end included, against one past the
		// largest integer.
		if c := strings.Compare(body[whole-19:], pastLong); c > 0 || c == 0 && !negative {
			n.kind = past(negative)
		}
	}
	if n.kind == integer {
		n.digits = integerValue(negative, digits)
	}
	return n, true
}

// past is the side of the range a number of that sign lies beyond.
func past(negative bool) numeralKind {
	if negative {
		return pastBottom
	}
	return pastTop
}

// integerValue is the integer the digits spell under their sign. At most nineteen digits within
// the range come here, and the smallest integer comes as its absolute value.
func integerValue(negative bool, digits string) int64 {
	value, _ := strconv.ParseUint(digits, 10, 64) // "" reads as 0
	if negative {
		return -int64(value)
	}
	return int64(value)
}

// compareNumeral orders two numeric strings as PHP does.
func compareNumeral(a string, x numeral, b string, y numeral) int {
	switch {
	case x.kind == integer && y.kind == integer:
		switch {
		case x.digits < y.digits:
			return -1
		case x.digits > y.digits:
			return 1
		}
		return 0
	case x.kind == integer && y.kind != inRange:
		return -beyond(y)
	case y.kind == integer && x.kind != inRange:
		return beyond(x)
	case x.value < y.value:
		return -1
	case x.value > y.value:
		return 1
	// Two values past the range on one side, or two of one infinite double, order as text.
	case (x.kind == y.kind && x.kind != inRange) || math.IsInf(x.value, 0):
		return strings.Compare(a, b)
	}
	return 0
}

// beyond is where a value that is not an integer lies against every integer.
func beyond(n numeral) int {
	if n.kind == pastBottom {
		return -1
	}
	return 1
}

// blankFree returns s without the six blanks PHP allows around a number.
func blankFree(s string) string {
	start, end := 0, len(s)
	for start < end && isBlank(s[start]) {
		start++
	}
	for end > start && isBlank(s[end-1]) {
		end--
	}
	return s[start:end]
}

// digitCount is the number of digits s starts with.
func digitCount(s string) int {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return i
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func isBlank(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}
