# Design

Internal notes for maintainers: the decisions. Not published on the docs site.

- `decisions/`: one file per decision (`NNNN-<slug>.md`): context, decision, consequences.

The coverage matrix is in `parity.toml`. The package is not security-sensitive: it reads the names
of the entries of one directory and no file, and it handles no secret and no untrusted input beyond
locale codes and aliases, which it only compares. A value of another type is no locale, never a
panic (`TestALocaleOfAnotherTypeIsNoLocale`).

## Rebuild the data

`internal/gen` builds all generated data files of the module from five pinned PHP packages:

- `data/native-names.json.gz`, `data/PROVENANCE.json` and `locale_gen.go` from
  `laravel-lang/native-locale-names` and `laravel-lang/locale-list`;
- `httpstatuses/data/http-statuses.json.gz` and `httpstatuses/data/PROVENANCE.json` from
  `laravel-lang/http-statuses` and `laravel-lang/library`;
- `attributes/data/attributes.json.gz` and `attributes/data/PROVENANCE.json` from
  `laravel-lang/attributes` and `laravel-lang/library`.

It reads each as Git objects from a checkout at the commit `internal/gen` pins, with Git's
replacement objects turned off and without Git's configuration from outside the checkout: a
checkout whose `HEAD` is another commit is refused.

Run it on checkouts you cloned yourself. The pin names the commit; it doesn't prove that the
object database of a checkout someone else prepared is GitHub's. For a checkout you don't trust,
fetch the pin into a fresh clone instead, and run `git fsck` there first.

```sh
git clone https://github.com/Laravel-Lang/native-locale-names /tmp/native-locale-names
git clone https://github.com/Laravel-Lang/locale-list /tmp/locale-list
git clone https://github.com/Laravel-Lang/http-statuses /tmp/http-statuses
git clone https://github.com/Laravel-Lang/attributes /tmp/attributes
git clone https://github.com/Laravel-Lang/library /tmp/library
git -C /tmp/native-locale-names checkout --detach 29d247897855a7bff9910090c94a262e7933d86d
git -C /tmp/locale-list checkout --detach a8c832b7f5c0eadc649c075c25f84be811348a6a
git -C /tmp/http-statuses checkout --detach db2dea20bca4f4d3038152f2df9d9b3ac3e6f0d1
git -C /tmp/attributes checkout --detach b59f4b4d94ebaae6edff50f1e77300d9f298d2b0
git -C /tmp/library checkout --detach 1181b800218b37985e338792c71405d5c741f4a6
export LOCALES_NATIVE_NAMES=/tmp/native-locale-names
export LOCALES_LOCALE_LIST=/tmp/locale-list
export LOCALES_HTTP_STATUSES=/tmp/http-statuses
export LOCALES_ATTRIBUTES=/tmp/attributes
export LOCALES_LIBRARY=/tmp/library
go run ./internal/gen
go run ./internal/gen -check   # fails when the committed files aren't what gen would write
```

The data of `laravel-lang/locale-names` isn't bundled: every row of it is two rows of
`native-locale-names`, and the tests prove that against the PHP fixtures for all 130 display
locales (`names:all:*`). After a re-pin, move the pins in `internal/gen/main.go` and
`internal/gen/translations.go` with the ones in `parity.toml`, regenerate, and commit the
generated files with the fixtures.

The gzip output depends on Go's `compress/flate`: regenerate with the toolchain `go.mod` names.

## How PHP is followed

- `internal/phpcmp` orders strings as PHP 8 does. Its rules were read off the running interpreter
  (PHP 8.5.12, the version of the fixtures' image), and its tests hold the answers PHP gave.
- The service replays the PHP source's steps in order: the language directory is read as `glob()`
  reads it (by name, no dot entries), the list is thinned as `Collection::unique()` thins it (the
  first of loosely equal values), and then sorted.
- Where PHP's own order is undefined (aliases that compare in a cycle), the port documents its
  order instead of guessing PHP's algorithm.
