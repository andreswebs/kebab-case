// Command kebab-case renames files and directories to kebab-case.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const usageText = `Rename files and directories to kebab-case.

Usage:
  kebab-case [--apply] PATH...

Without --apply nothing is changed: the renames are only listed.

A directory PATH has everything below it renamed, but keeps its own name.
Any other PATH is renamed itself. Hidden entries (names starting with a dot)
found below a directory are left alone. Symbolic links are renamed but never
followed.

An entry is skipped and reported when renaming it would clash with another
entry in its directory, or would leave it with no name. Everything else is
still renamed, and the exit code is 1.

Some names are kept exactly as they are, along with everything below them
when they are directories, because tools look them up by that spelling. The
built-in list is at the end of this help. Add your own names or glob patterns,
separated by "%[1]c", in the environment variable %[2]s.

Flags:
  --apply   rename, instead of only listing the renames
  --help    show this help

Flags go before paths.

Examples:
  kebab-case .                    list what would be renamed below here
  kebab-case --apply .            rename everything below here
  kebab-case --apply "My Notes.md" "Old Photos"
  %[2]s="Vendor Stuff%[1]c*.PDF" kebab-case --apply .

Kept names:
%[3]s`

// usage returns the help text, ending with the built-in keep list.
func usage() string {
	var list strings.Builder
	line := " "
	for _, pattern := range defaultKeep {
		if len(line)+1+len(pattern) > 78 {
			list.WriteString(line)
			list.WriteString("\n")
			line = " "
		}
		line += " " + pattern
	}
	list.WriteString(line)
	list.WriteString("\n")
	return fmt.Sprintf(usageText, os.PathListSeparator, keepEnvVar, list.String())
}

// run executes the command with the given arguments and returns an OS exit code
func run(args []string, stdout, stderr io.Writer) int {
	// Output is best effort: a failed write to the terminal is not worth failing the run.
	say := func(w io.Writer, format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }

	flags := flag.NewFlagSet("kebab-case", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	doApply := flags.Bool("apply", false, "")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			say(stdout, "%s", usage())
			return 0
		}
		say(stderr, "error: %v\n\n%s", err, usage())
		return 2
	}
	if flags.NArg() == 0 {
		say(stderr, "error: no path given\n\n%s", usage())
		return 2
	}

	keep, err := newKeepList(append(slices.Clone(defaultKeep), filepath.SplitList(os.Getenv(keepEnvVar))...))
	if err != nil {
		say(stderr, "error: %s: %v\n", keepEnvVar, err)
		return 2
	}

	renames, skipped, err := plan(flags.Args(), keep)
	if err != nil {
		say(stderr, "error: %v\n", err)
		return 1
	}

	for _, r := range renames {
		say(stdout, "%s -> %s\n", filepath.Join(r.dir, r.from), r.to)
	}
	for _, s := range skipped {
		say(stderr, "skipped: %s\n", s)
	}

	code := 0
	if len(skipped) > 0 {
		code = 1
	}

	if !*doApply {
		say(stderr, "%d to rename, %d skipped. Nothing was changed; run again with --apply to rename.\n", len(renames), len(skipped))
		return code
	}

	errs := apply(renames)
	for _, err := range errs {
		say(stderr, "error: %v\n", err)
	}
	say(stderr, "%d renamed, %d failed, %d skipped.\n", len(renames)-len(errs), len(errs), len(skipped))
	if len(errs) > 0 {
		code = 1
	}
	return code
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
