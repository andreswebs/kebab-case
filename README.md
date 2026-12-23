# kebab-case

Go CLI that renames files and directories recursively to [kebab-case](https://en.wiktionary.org/wiki/kebab_case).

## Install

```sh
go install github.com/andreswebs/kebab-case@latest
```

## Usage

```sh
kebab-case [--apply] PATH...
```

Without `--apply` nothing is changed. The renames are only listed, so you can check them first:

```sh
kebab-case "${TARGET_DIR}"
```

```txt
photos/Summer Trip -> summer-trip
photos/Summer Trip/IMG 0001.jpg -> img-0001.jpg
2 to rename, 0 skipped. Nothing was changed; run again with --apply to rename.
```

When the list looks right, rename:

```sh
kebab-case --apply "${TARGET_DIR}"
```

Flags go before paths.

## What gets renamed

- A directory given as a path has everything below it renamed, but keeps its own name. Running `kebab-case --apply .` is therefore safe for the directory you are in.
- Any other path given is renamed itself.
- Hidden entries (names starting with a dot, such as `.git`) found below a directory are left alone, and nothing inside them is touched.
- Symbolic links are renamed but never followed.
- A file's extension is lowercased: `Photo.JPG` becomes `photo.jpg`. Directories have no extension, so `v1.2 Release` becomes `v1.2-release`.
- Names on the keep list are left exactly as they are.
- Accents are removed from Latin letters: `Été Straße.txt` becomes `ete-strasse.txt`. This works whether the name is stored in composed or decomposed Unicode form. Names in other scripts, such as Cyrillic or Japanese, keep their letters and only get lowercased and dashed.

## Kept names

Some names are looked up by tools under one exact spelling, so renaming them breaks something. These are never renamed, and when one is a directory nothing below it is touched either.

The built-in list covers:

- project documents such as `README*`, `LICENSE*`, `CHANGELOG*` and `CONTRIBUTING*`
- build and container files such as `Makefile`, `Dockerfile`, `CMakeLists.txt` and `Jenkinsfile`
- ecosystem files such as `Cargo.toml`, `Gemfile`, `Pipfile` and `Package.swift`
- names other code depends on, such as `__init__.py`, `*_test.go` and `node_modules`

Run `kebab-case --help` for the full list.

To keep more names, set `KEBAB_CASE_KEEP` to a list of names or glob patterns, separated the same way as `PATH` entries (`:` on Linux and macOS, `;` on Windows):

```sh
export KEBAB_CASE_KEEP="Vendor Stuff:*.PDF"
kebab-case --apply "${TARGET_DIR}"
```

A pattern is matched against the name of each entry, not its path. The variable adds to the built-in list; it cannot remove names from it.

## Safety

There is no undo, so the tool never replaces a file. An entry is skipped when renaming it would clash with another entry in the same directory, or would leave it with no name. Skipped entries are reported, everything else is still renamed, and the exit code is 1:

```txt
skipped: photos: ["My File.txt" "MyFile.txt" "my-file.txt"] would all be named "my-file.txt"
```

Rename or move those entries by hand, then run again. Names are compared without regard to case, because on macOS and Windows two names that differ only in case are the same file.

Renaming can still change names that other programs rely on, if they are not on the keep list. Read the listing before using `--apply`.

## Exit codes

| Code | Meaning                                                            |
| ---- | ------------------------------------------------------------------ |
| 0    | Success                                                            |
| 1    | A path could not be read, an entry was skipped, or a rename failed |
| 2    | Wrong usage                                                        |

## Authors

**Andre Silva** - [@andreswebs](https://github.com/andreswebs)

## License

This project is licensed under the [GPL-3.0-or-later](LICENSE).
