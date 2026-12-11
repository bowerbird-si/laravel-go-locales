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

## Decision

- The language directory the adapter finds itself is held to the application's base path: it is
  used only where the path the system resolves it to lies inside the resolved base path, and
  otherwise it gives no installed locale.
- A language directory set in code, `Config.LangPath`, is read wherever it is, and is then the
  boundary of its own: its entries and its `vendor` directory may lead anywhere inside it and
  nowhere outside it.
- In the core, an empty `Application.LangPath` means that there are no translations: no directory
  is read. `"."` is the working directory, as any other path is.
- Every directory is resolved before it is read, `vendor` included, and a name that can't give an
  installed locale isn't resolved at all.
- `IsInstalled` asks for the installed list only for a code that list can hold: a canonical code,
  a code an alias is configured for, the current or the fallback locale, or a numeral where an
  alias is one.

## Consequences

- A link in the project to a directory outside it installs nothing. An application that keeps its
  translations elsewhere sets `LangPath`; `TestTheLanguageDirectoryIsHeldToTheApplication` covers
  both.
- The check compares resolved paths, so a sibling directory whose name has the project's name as
  its prefix is outside, and the filesystem root holds everything.
- The check and the read are two steps: a directory whose links change between them is read as it
  is then. The package opens no file in it, so that can add or remove a name, nothing more.
