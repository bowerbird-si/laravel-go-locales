# 0003: The locale argument is any

Date: 2026-12-11.

## Context

PHP's methods take `Locale|LocaleData|string|null`. Go has no union types. Three shapes were
considered:

- a sealed interface that `Locale`, `LocaleData` and a named string type implement: type-safe, but
  a string literal doesn't satisfy an interface, so `Info(ctx, "fr")` wouldn't compile and every
  call would wrap its string;
- a parameter of type `Locale`, a string type: a literal would pass, but a `LocaleData` would lose
  the code and the alias it carries apart, and nil, PHP's null, couldn't be told from `""`;
- `any`, checked at runtime.

## Decision

`Arg` is an alias of `any`. `parts` says what an argument is: nil, a string, a `LocaleData` or a
pointer to one, or a value of another type. `AcceptsInput` and `Normalize` are PHP's own, so the
two abilities the Rust port had to diverge on are covered here.

A value of another type is no locale, and it never panics:

- `IsAvailable`, `IsInstalled` and `IsProtected` answer false, `FromAlias` and `ToAlias` answer
  false, and `Set` changes nothing;
- `Info`, `One` and `All` return an error that matches `ErrInvalidArgument`, which names the type
  and never the value.

Only `string`, `Locale`, `LocaleData` and `*LocaleData` are locales. A value of any other
string-kinded type is refused, as PHP refuses anything but its four types.

## Consequences

- Every form PHP takes passes as it is, a string literal included.
- A wrong type is found at runtime, by a test or by `AcceptsInput`, not by the compiler. Untrusted
  input arrives as a string or as a decoded value of any type: a decoded number or object makes the
  call fail the same way as an unknown locale, without a panic.
- The type switch is the one place that knows the accepted types; every lookup goes through it.
