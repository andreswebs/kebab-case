# kebab-case

CLI that recursively renames files and directories to kebab-case. It plans every rename first, skips the unsafe ones, and applies the rest in parallel by directory.

## Layout

Single `main` package at the repo root:

- [main.go](main.go): entrypoint, flag parsing, output and exit codes in `run(args, stdout, stderr)`
- [format.go](format.go): `Format(string) string`, the core string transform (regex pipeline)
- [rename.go](rename.go): `plan` (read-only walk that produces the renames and the skipped entries) and `apply` (performs them)
- [keep.go](keep.go): the built-in list of names that are never renamed, and the `KEBAB_CASE_KEEP` matching
- [main_test.go](main_test.go): table-driven test for `Format`
- [rename_test.go](rename_test.go): `t.TempDir`-based tests that drive the whole command through `run`

## Commands

```sh
make build      # the full gate (fmt-check, vet, lint, race tests), then compile into bin/
make validate   # the gate without compiling
make help       # every target
```

CI runs `make build`: [.github/workflows/ci.yml](.github/workflows/ci.yml). The golangci-lint version installed there should match the one used locally; lint rules are in [.golangci.yml](.golangci.yml). Dependency updates come from [.github/dependabot.yml](.github/dependabot.yml).

## Conventions worth knowing

- `Format` is the source of truth for the transform. When adding a character class or rule, extend the regex pipeline there and add a row to the table in [main_test.go](main_test.go).
- Accent removal in `Format` applies to Latin letters only, through Unicode decomposition (`golang.org/x/text`), plus a small table for letters that do not decompose (such as `ß` and `ø`). Do not strip marks from other scripts: there they are part of the spelling.
- Nothing is renamed unless `--apply` is given. `plan` leaves out any rename that would clash with another entry in the same directory or leave an entry with no name, and reports it as skipped. Keep every safety check in `plan`, so the listing shown without `--apply` is exactly what `--apply` does.
- `plan` never follows symbolic links, leaves hidden and kept entries alone (including everything below them), and does not rename a directory given as an argument.
- When adding a default to the keep list in [keep.go](keep.go), add the name to `TestRun_WellKnownNamesAreKept`.
- `apply` runs one goroutine per directory, deepest level first, bounded by the CPU count. The renames inside one directory stay on a single goroutine, in order. Do not go back to a goroutine per entry: siblings then race each other, and a directory can be renamed while its contents are still being renamed.
- Test behaviour through `run` with real temp directories, not through `plan` or `apply` directly.
