# Design

Internal notes for maintainers: the decisions. Not published on the docs site.

- `decisions/`: one file per decision (`NNNN-<slug>.md`): context, decision, consequences.

The coverage matrix is in `parity.toml`. The package is not security-sensitive: it reads the names
of the entries of one directory and no file, and it handles no secret and no untrusted input beyond
locale codes and aliases, which it only compares. A value of another type is no locale, never a
panic (`TestALocaleOfAnotherTypeIsNoLocale`).

## Rebuild the data

`internal/gen` builds `data/native-names.json.gz`, `data/PROVENANCE.json` and `locale_gen.go` from
two of the pinned PHP packages. It reads each as Git objects from a checkout at the commit
`internal/gen` pins, with Git's replacement objects turned off and without Git's configuration
from outside the checkout: a checkout whose `HEAD` is another commit is refused.

Run it on a checkout you cloned yourself. The pin names the commit; it doesn't prove that the
object database of a checkout someone else prepared is GitHub's. For a checkout you don't trust,
fetch the pin into a fresh clone instead, and run `git fsck` there first.

```sh
git clone https://github.com/Laravel-Lang/native-locale-names /tmp/native-locale-names
git clone https://github.com/Laravel-Lang/locale-list /tmp/locale-list
git -C /tmp/native-locale-names checkout --detach 29d247897855a7bff9910090c94a262e7933d86d
git -C /tmp/locale-list checkout --detach a8c832b7f5c0eadc649c075c25f84be811348a6a
LOCALES_NATIVE_NAMES=/tmp/native-locale-names LOCALES_LOCALE_LIST=/tmp/locale-list go run ./internal/gen
go run ./internal/gen -check   # fails when the committed files aren't what gen would write
```

The data of `laravel-lang/locale-names` isn't bundled: every row of it is two rows of
`native-locale-names`, and the tests prove that against the PHP fixtures for all 130 display
locales (`names:all:*`). After a re-pin, move the pins in `internal/gen/main.go` with the ones in
`parity.toml`, regenerate, and commit the three files with the fixtures.

The gzip output depends on Go's `compress/flate`: regenerate with the toolchain `go.mod` names.

## How PHP is followed

- `internal/phpcmp` orders strings as PHP 8 does. Its rules were read off the running interpreter
  (PHP 8.5.12, the version of the fixtures' image), and its tests hold the answers PHP gave.
- The service replays the PHP source's steps in order: the language directory is read as `glob()`
  reads it (by name, no dot entries), the list is thinned as `Collection::unique()` thins it (the
  first of loosely equal values), and then sorted.
- Where PHP's own order is undefined (aliases that compare in a cycle), the port documents its
  order instead of guessing PHP's algorithm.
