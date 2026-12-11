package phpcmp

import (
	"slices"
	"testing"
)

// The answers PHP 8.5.12 gave when it was run against these pairs.
var answers = []struct {
	a, b string
	want int
}{
	{"10", "9", 1},
	{"2", "10", -1},
	{"10", "1a", -1},
	{"1a", "2", -1},
	{"01", "1", 0},
	{"007", "7", 0},
	{"1.0", "1", 0},
	{"1 ", "1\t", 0},
	{"\v1\f", " 1", 0},
	{"+1", "1", 0},
	{"-0", "0", 0},
	{"-0", "0.0", 0},
	{"0.0", "-0.0", 0},
	{".5", "0.5", 0},
	{"5.", "5.0", 0},
	{"1e3", "1000", 0},
	{"1E2", "100.0", 0},
	{"1e+2", "100", 0},
	{"0x1A", "16", -1},
	{"1_000", "1000", 1},
	{"- 1", "-1", -1},
	{"e5", "", 1},
	{".", "", 1},
	{"abc", "abd", -1},
	{"de-CH", "de_CH", -1},
	{"pt_BR", "pt-br", 1},
	{"", "", 0},
	// Integers compare exactly, where a double would have lost the difference.
	{"9007199254740993", "9007199254740992", 1},
	{"9223372036854775807", "9223372036854775806", 1},
	{"-9223372036854775808", "-9223372036854775807", -1},
	// An integer and a double compare as doubles, as the integer's own double rounds it.
	{"9007199254740993", "9007199254740993.0", 0},
	{"4503599627370497", "4503599627370496.0", 1},
	{"9223372036854775807", "9223372036854775806.5", 0},
	{"2.5", "2", 1},
	// A value past the range of integers lies beyond every integer, on its side.
	{"9223372036854775807", "9223372036854775808", -1},
	{"21", "20000000000000000000e-18", -1},
	{"-20000000000000000000e-18", "-21", -1},
	{"-20000000000000000000e-18", "-20", -1},
	{"20.0", "20000000000000000000e-18", 0},
	{"9223372036854775808", "9.223372036854776e18", 0},
	// Two values past the range on one side that are one double order as text.
	{"9223372036854775808", "9223372036854775809", -1},
	{"-9223372036854775809", "-9223372036854775810", -1},
	{"18446744073709551616", "18446744073709551617", -1},
	{"99999999999999999999", "99999999999999999998", 1},
	{"0009223372036854775808", "9223372036854775808", -1},
	// A double past the top is infinite, and two of one infinity order as text.
	{"1e999", "9223372036854775808", 1},
	{"1e999", "2e999", -1},
	{"1e999", "1e1000", 1},
	{"-1e999", "-2e999", -1},
	{"-1e999", "-9223372036854775809", -1},
	{"1e999 ", "1e999", 1},
	// A double that underflows is zero.
	{"1e-999", "0", 0},
	{"1e-999", "1e-9999", 0},
	{"1e-999", "01", -1},
	{"4.9e-324", "1e-400", 1},
	// Blanks around a number, and the digits that aren't one.
	{"\t1", "1", 0},
	{"1\r\n", "1", 0},
	{"-00", "-0.0", 0},
	{"--1", "1", -1},
	{"1..2", "1.2", -1},
	{"１", "1", 1},
}

func TestCompareHoldsTheAnswersPHPGave(t *testing.T) {
	for _, test := range answers {
		if got := Compare(test.a, test.b); got != test.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", test.a, test.b, got, test.want)
		}
		// The other way round gives the other sign, and a value is equal to itself.
		if want := -test.want; Compare(test.b, test.a) != want {
			t.Errorf("Compare(%q, %q) = %d, want %d", test.b, test.a, Compare(test.b, test.a), want)
		}
		if Compare(test.a, test.a) != 0 || !Equal(test.a, test.a) {
			t.Errorf("%q is not equal to itself", test.a)
		}
	}
}

func TestEqualIsPHPLooseEquality(t *testing.T) {
	equal := [][2]string{{"01", "1"}, {"1", "1.0"}, {"1.0", "1 "}, {"0", "-0"}, {" 2", "2.000"}}
	for _, pair := range equal {
		if !Equal(pair[0], pair[1]) || !Equal(pair[1], pair[0]) {
			t.Errorf("PHP's == holds for %q and %q, Equal says it doesn't", pair[0], pair[1])
		}
	}
	distinct := [][2]string{{"1", "01x"}, {"0a", "0"}, {"1", " 1x"}, {"10", "9"}}
	for _, pair := range distinct {
		if Equal(pair[0], pair[1]) {
			t.Errorf("PHP's == doesn't hold for %q and %q, Equal says it does", pair[0], pair[1])
		}
	}
}

// Sort is stable, as PHP's sort() is, and orders numbers as numbers and text as text.
func TestSortOrdersAsPHPDoes(t *testing.T) {
	got := []string{"x", "10", "b", "9", "a", "2", "c"}
	Sort(got)
	if want := []string{"2", "9", "10", "a", "b", "c", "x"}; !slices.Equal(got, want) {
		t.Errorf("Sort gave %q, want %q", got, want)
	}

	// Names that are equal keep their order, and a direction is the comparison reversed.
	type entry struct{ name, code string }
	entries := []entry{{"same", "second"}, {"x", "first"}, {"same", "third"}, {"a", "fourth"}}
	SortFunc(entries, func(a, b entry) int { return Compare(a.name, b.name) })
	want := []entry{{"a", "fourth"}, {"same", "second"}, {"same", "third"}, {"x", "first"}}
	if !slices.Equal(entries, want) {
		t.Errorf("SortFunc gave %v, want %v", entries, want)
	}
	SortFunc(entries, func(a, b entry) int { return Compare(b.name, a.name) })
	if want = []entry{{"x", "first"}, {"same", "second"}, {"same", "third"}, {"a", "fourth"}}; !slices.Equal(entries, want) {
		t.Errorf("SortFunc descending gave %v, want %v", entries, want)
	}
}

// PHP's comparison is no total order: "2" < "10" < "1a" < "2". The sort still ends, and every
// value is still there once.
func TestSortEndsWhenTheOrderIsACycle(t *testing.T) {
	got := []string{"1a", "2", "10", "fr", "de"}
	Sort(got)
	sorted := slices.Sorted(slices.Values(got))
	if want := []string{"10", "1a", "2", "de", "fr"}; !slices.Equal(sorted, want) {
		t.Errorf("Sort lost or added a value: %q", got)
	}
	again := []string{"1a", "2", "10", "fr", "de"}
	Sort(again)
	if !slices.Equal(got, again) {
		t.Errorf("Sort of the same list gave %q and then %q", got, again)
	}
}

// Collection::unique() keeps the first of loosely equal values, whichever comes next: "01", "1"
// and "1.0" are one value.
func TestUniqueKeepsTheFirstOfEqualValues(t *testing.T) {
	got := Unique([]string{"01", "0", "1.0", "a", "1", "-0", "1 ", "b"})
	if want := []string{"01", "0", "a", "b"}; !slices.Equal(got, want) {
		t.Errorf("Unique gave %q, want %q", got, want)
	}
	if got := Unique([]string{"1", "2", "01", "3", "1.0", "2.0"}); !slices.Equal(got, []string{"1", "2", "3"}) {
		t.Errorf("Unique gave %q, want the first three", got)
	}
}
