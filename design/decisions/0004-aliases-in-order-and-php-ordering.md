# 0004: Aliases in order, and PHP's own ordering

Date: 2026-12-11.

## Context

PHP keeps the aliases in an array and flips it on every lookup: `array_flip()` lets the last code
that has an alias win it, in the order the pairs were added. Its lists are thinned with
`Collection::unique()`, which compares loosely (`"01"` and `"1"` are one value) and keeps the
first, and ordered with `sort()`, which compares two numeric strings as numbers and any other two
strings as text. That comparison is no total order: `"2" < "10" < "1a" < "2"`.

## Decision

- `Aliases` is a slice of pairs, in the order the application gives them. The index is built once,
  by `newIndex`, with the two maps PHP builds on every lookup.
- `internal/phpcmp` holds PHP's comparison, read off the running interpreter. The port's lists are
  ordered with an insertion sort that only asks that comparison, and thinned by comparing each
  value with every value kept, as `in_array()` does.
- The language directory is read as `glob()` reads it: by name, without the entries that start with
  a dot. A name that can't give an installed locale, by code or by alias, isn't resolved. An exact
  duplicate is dropped when it is met, which leaves `unique()`'s result the same at a cost that
  doesn't grow with the directory.
- Where the comparison has a cycle, the port keeps its own order and says so in the README.

## Consequences

- The fixtures that pin the edge cases pass: `numeric`, `numeric-mixed`, `overlapping` and
  `shadowed`, and the lookups by `LocaleData` (`locales:*:set:data-fr`).
- An alias whose code isn't one of the 129 is read as PHP reads it. It can shadow a locale there,
  and the port answers the same; `Data` returns an error where PHP then throws.
- The cost of `Installed` grows with the entries of the directory: `os.ReadDir` reads and sorts
  them all before a name that can't give a locale is dropped, and such a name isn't resolved. It
  is quadratic in at most the locales. `IsInstalled` reads the directory only for a code its list
  can hold: a canonical code, a code an alias is configured for, the current or the fallback
  locale, or a numeral where an alias is one. A request that asks for any other string costs no
  reading.
- A code written like an integer stays the string it is. PHP makes it an integer key and fails on
  every lookup of its alias; the README lists the difference, with what an alias of an alias does.
