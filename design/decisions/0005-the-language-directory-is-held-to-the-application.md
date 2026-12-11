# 0005: The language directory is held to the application

Date: 2026-12-11.

## Context

PHP's `Locales::installed()` lists the translations in the language directory, `lang_path()`. Its
filesystem helper resolves every entry and throws a `SourcePathException` for one that leads out of
`base_path()`, because it writes and deletes there too. The port opens no file, so it leaves such
an entry out instead of failing the whole list.

The first release gate found three ways out of that rule. The adapter chose `resources/lang` with
`os.Stat`, which follows a link, and the core then made that directory its own boundary: a link in
the project to a directory outside it made the locales there installed. The `vendor` directory was
read before its entries were checked against the boundary. And an empty language path resolved to
the working directory.

The recheck of the fixes found three more. A `LangPath` inside the project got another boundary
when it was written relative than when it was written absolute. `..` was collapsed before the
links were read, where PHP's `realpath()` applies it after. And the README said a code written
like an integer is never installed, which an alias of an alias disproves.

## Decision

- The language directory the adapter finds itself is held to the application's base path: it is
  used only where the path the system resolves it to lies inside the resolved base path, and
  otherwise it gives no installed locale.
- A language directory set in code, `Config.LangPath`, is read wherever it is, however it is
  spelled. Inside the base path it follows the rule of the directory the adapter finds, because
  that is PHP's rule: its entries and its `vendor` directory may lead anywhere in the base path.
  Outside the base path, where PHP refuses the whole list, it is the boundary of its own.
- In the core, an empty `Application.LangPath` means that there are no translations: no directory
  is read. `"."` is the working directory, as any other path is.
- A path is resolved as PHP's `realpath()` resolves it, in `internal/fspath`: `..` counts after
  the links before it were resolved, and a path with a missing component doesn't resolve. The path
  is made absolute without collapsing it first, because `filepath.Abs` and `filepath.Join` apply
  `..` before any link is read. A path that doesn't resolve, a file, or a path that leaves the
  project gives no installed locale.
- Every directory is resolved before it is read, `vendor` included, and a name that can't give an
  installed locale isn't resolved at all.
- `IsInstalled` asks for the installed list only for a code that list can hold: a canonical code,
  a code an alias is configured for, the current or the fallback locale, or a numeral where an
  alias is one.

## Consequences

- A link in the project to a directory outside it installs nothing. An application that keeps its
  translations elsewhere sets `LangPath`; `TestTheLanguageDirectoryIsHeldToTheApplication` covers
  both.
- A language directory set in code inside the project counts an entry that leads to another file
  or directory of the project, as PHP does, whatever the spelling of the path.
  `TestALanguageDirectorySetInCodeInsideTheApplicationFollowsIt` and
  `TestTheLanguagePathIsResolvedAsPHPResolvesIt` hold PHP's answers.
- The check compares resolved paths, so a sibling directory whose name has the project's name as
  its prefix is outside, and the filesystem root holds everything.
- The check and the read are two steps: a directory whose links change between them is read as it
  is then. The package opens no file in it, so that can add or remove a name, nothing more.
