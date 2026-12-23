package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// makeTree creates the given slash-separated paths under a new temp dir.
// A path ending in "/" is a directory; any other is a file holding its own path.
func makeTree(t *testing.T, paths ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, p := range paths {
		full := filepath.Join(root, filepath.FromSlash(p))
		if strings.HasSuffix(p, "/") {
			if err := os.MkdirAll(full, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(p), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// listTree returns every path under root, slash-separated and sorted.
func listTree(t *testing.T, root string) []string {
	t.Helper()
	var got []string
	err := filepath.WalkDir(root, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		got = append(got, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

func assertTree(t *testing.T, root string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := listTree(t, root); !slices.Equal(got, want) {
		t.Errorf("tree mismatch\n got: %q\nwant: %q", got, want)
	}
}

func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRun_WithoutApplyPrintsPlanAndChangesNothing(t *testing.T) {
	root := makeTree(t, "My File.txt")

	code, stdout, stderr := runCLI(root)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	if want := "My File.txt -> my-file.txt"; !strings.Contains(stdout, want) {
		t.Errorf("stdout = %q, want it to contain %q", stdout, want)
	}
	if want := "--apply"; !strings.Contains(stderr, want) {
		t.Errorf("stderr = %q, want it to mention %q", stderr, want)
	}
	assertTree(t, root, "My File.txt")
}

func TestRun_ApplyRenamesNestedTreeButNotTheRoot(t *testing.T) {
	parent := makeTree(t,
		"My Root/Top File.txt",
		"My Root/Sub Dir/InnerFile.md",
		"My Root/Sub Dir/Deeper Dir/leafFile",
		"My Root/Empty Dir/",
	)
	root := filepath.Join(parent, "My Root")

	code, _, stderr := runCLI("--apply", root)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	assertTree(t, parent,
		"My Root",
		"My Root/top-file.txt",
		"My Root/sub-dir",
		"My Root/sub-dir/inner-file.md",
		"My Root/sub-dir/deeper-dir",
		"My Root/sub-dir/deeper-dir/leaf-file",
		"My Root/empty-dir",
	)
}

func TestRun_SymlinksAreRenamedButNeverFollowed(t *testing.T) {
	parent := makeTree(t, "outside/Do Not Touch.txt", "inside/Real File.txt")
	inside := filepath.Join(parent, "inside")
	if err := os.Symlink(filepath.Join(parent, "outside"), filepath.Join(inside, "My Link")); err != nil {
		t.Skipf("cannot create symlinks here: %v", err)
	}
	if err := os.Symlink(inside, filepath.Join(inside, "Loop Back")); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCLI("--apply", inside)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	assertTree(t, filepath.Join(parent, "outside"), "Do Not Touch.txt")
	entries, err := os.ReadDir(inside)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if want := []string{"loop-back", "my-link", "real-file.txt"}; !slices.Equal(got, want) {
		t.Errorf("inside = %q, want %q", got, want)
	}
}

func TestRun_HiddenEntriesAreLeftAlone(t *testing.T) {
	root := makeTree(t,
		".git/HEAD",
		".git/ORIG_HEAD",
		".Env Local.json",
		"Normal File.txt",
	)

	code, _, stderr := runCLI("--apply", root)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	assertTree(t, root,
		".git",
		".git/HEAD",
		".git/ORIG_HEAD",
		".Env Local.json",
		"normal-file.txt",
	)
}

func TestRun_EveryRenameFailureIsReported(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	root := makeTree(t, "first/Bad One.txt", "second/Bad Two.txt", "third/Good One.txt")
	for _, name := range []string{"first", "second"} {
		dir := filepath.Join(root, name)
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	}

	code, _, stderr := runCLI("--apply", root)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	for _, want := range []string{"Bad One.txt", "Bad Two.txt"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to name %q", stderr, want)
		}
	}
	assertTree(t, root,
		"first", "first/Bad One.txt",
		"second", "second/Bad Two.txt",
		"third", "third/good-one.txt",
	)
}

func TestRun_FileArgumentsAndSeveralPaths(t *testing.T) {
	root := makeTree(t,
		"My File.txt",
		"Left Alone.txt",
		".Hidden Thing.txt",
		"Other Dir/Inner File.txt",
	)

	code, _, stderr := runCLI("--apply",
		filepath.Join(root, "My File.txt"),
		filepath.Join(root, ".Hidden Thing.txt"),
		filepath.Join(root, "Other Dir"),
	)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	assertTree(t, root,
		"my-file.txt",
		"Left Alone.txt",
		".hidden-thing.txt",
		"Other Dir",
		"Other Dir/inner-file.txt",
	)
}

func TestRun_DotAsRootRenamesParentsAfterTheirContents(t *testing.T) {
	var paths []string
	for i := range 300 {
		paths = append(paths, "Sub Dir/Some File "+string(rune('a'+i%26))+strings.Repeat("x", i/26)+".txt")
	}
	root := makeTree(t, paths...)
	t.Chdir(root)

	code, _, stderr := runCLI("--apply", ".")

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %.300s)", code, stderr)
	}
	if left := listTree(t, root); slices.ContainsFunc(left, func(p string) bool { return strings.Contains(p, " ") }) {
		t.Errorf("some entries were not renamed, e.g. %q", left[0])
	}
}

func TestRun_OverlappingPathsAreHandledOnce(t *testing.T) {
	root := makeTree(t, "Sub Dir/Inner File.txt")
	t.Chdir(root)

	code, _, stderr := runCLI("--apply", "Sub Dir", ".", root)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	assertTree(t, root, "sub-dir", "sub-dir/inner-file.txt")
}

func TestRun_HelpExplainsUsage(t *testing.T) {
	code, stdout, _ := runCLI("--help")

	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	for _, want := range []string{"Usage:", "--apply", "Examples:"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout = %q, want it to contain %q", stdout, want)
		}
	}
}

func TestRun_NoPathIsAUsageError(t *testing.T) {
	code, stdout, stderr := runCLI("--apply")

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want it empty", stdout)
	}
	if want := "Usage:"; !strings.Contains(stderr, want) {
		t.Errorf("stderr = %q, want it to contain %q", stderr, want)
	}
}

func TestRun_ClashingEntriesAreSkippedAndTheRestRenamed(t *testing.T) {
	root := makeTree(t,
		"My File.txt",
		"my-file.txt",
		"Other Name.txt",
		"Sub Dir/Fine Name.txt",
		"Sub Dir/SameName",
		"Sub Dir/Same Name",
	)

	code, stdout, stderr := runCLI("--apply", root)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	for _, want := range []string{"skipped", "My File.txt", "my-file.txt", "SameName", "Same Name"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
	if strings.Contains(stdout, "My File.txt") {
		t.Errorf("stdout = %q, want no rename listed for a skipped entry", stdout)
	}
	assertTree(t, root,
		"My File.txt",
		"my-file.txt",
		"other-name.txt",
		"sub-dir",
		"sub-dir/fine-name.txt",
		"sub-dir/SameName",
		"sub-dir/Same Name",
	)
}

func TestRun_NameThatFormatsToNothingIsSkipped(t *testing.T) {
	root := makeTree(t, "?.txt", "Good Name.txt")

	code, _, stderr := runCLI("--apply", root)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if want := "?.txt"; !strings.Contains(stderr, want) {
		t.Errorf("stderr = %q, want it to name %q", stderr, want)
	}
	assertTree(t, root, "?.txt", "good-name.txt")
}

func TestRun_FileArgumentClashingWithSiblingIsSkipped(t *testing.T) {
	root := makeTree(t, "My File.txt", "my-file.txt", "Other File.txt")

	code, _, _ := runCLI("--apply", filepath.Join(root, "My File.txt"), filepath.Join(root, "Other File.txt"))

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	assertTree(t, root, "My File.txt", "my-file.txt", "other-file.txt")
}

func TestRun_ListingReportsSkippedEntriesToo(t *testing.T) {
	root := makeTree(t, "My File.txt", "my-file.txt", "Other Name.txt")

	code, stdout, stderr := runCLI(root)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if want := "Other Name.txt -> other-name.txt"; !strings.Contains(stdout, want) {
		t.Errorf("stdout = %q, want it to contain %q", stdout, want)
	}
	if want := "skipped"; !strings.Contains(stderr, want) {
		t.Errorf("stderr = %q, want it to contain %q", stderr, want)
	}
	assertTree(t, root, "My File.txt", "my-file.txt", "Other Name.txt")
}

func TestRun_Extensions(t *testing.T) {
	root := makeTree(t,
		"Photo One.JPG",
		"archive.TAR.gz",
		"Mr. Smith Letter",
		"v1.2 Release/",
		"My.Dir Name/",
	)

	code, _, stderr := runCLI("--apply", root)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	assertTree(t, root,
		"photo-one.jpg",
		"archive.tar.gz",
		"mr-smith-letter",
		"v1.2-release",
		"my.dir-name",
	)
}

func TestRun_WellKnownNamesAreKept(t *testing.T) {
	paths := []string{
		"README.md",
		"LICENSE",
		"UNLICENSE",
		"CHANGELOG.md",
		"Makefile",
		"Dockerfile",
		"Dockerfile.dev",
		"CMakeLists.txt",
		"Cargo.toml",
		"pkg/__init__.py",
		"pkg/thing_test.go",
		"node_modules/Some Pkg/Index File.js",
		"__pycache__/Cached Thing.pyc",
	}
	root := makeTree(t, append(paths, "Regular File.txt", "pkg/Other Thing.go")...)

	code, stdout, stderr := runCLI("--apply", root)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	if want := "2 renamed"; !strings.Contains(stderr, want) {
		t.Errorf("stderr = %q, want it to contain %q (stdout: %s)", stderr, want, stdout)
	}
	for _, p := range append(paths, "regular-file.txt", "pkg/other-thing.go") {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestRun_KeepEnvVarAddsNames(t *testing.T) {
	root := makeTree(t,
		"My Special File.txt",
		"Report 2024.PDF",
		"Vendor Stuff/Inner File.txt",
		"README.md",
		"Regular File.txt",
	)
	t.Setenv("KEBAB_CASE_KEEP", strings.Join([]string{"My Special File.txt", "*.PDF", "Vendor Stuff"}, string(os.PathListSeparator)))

	code, _, stderr := runCLI("--apply", root)

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	assertTree(t, root,
		"My Special File.txt",
		"Report 2024.PDF",
		"Vendor Stuff",
		"Vendor Stuff/Inner File.txt",
		"README.md",
		"regular-file.txt",
	)
}

func TestRun_KeptNameGivenAsArgumentIsStillKept(t *testing.T) {
	root := makeTree(t, "README.md", "Other File.txt")

	code, _, stderr := runCLI("--apply", filepath.Join(root, "README.md"), filepath.Join(root, "Other File.txt"))

	if code != 0 {
		t.Errorf("exit code = %d, want 0 (stderr: %s)", code, stderr)
	}
	assertTree(t, root, "README.md", "other-file.txt")
}

func TestRun_BadKeepPatternIsAUsageError(t *testing.T) {
	root := makeTree(t, "Regular File.txt")
	t.Setenv("KEBAB_CASE_KEEP", "[unclosed")

	code, _, stderr := runCLI("--apply", root)

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	for _, want := range []string{"KEBAB_CASE_KEEP", "[unclosed"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
	assertTree(t, root, "Regular File.txt")
}

func TestRun_HelpListsKeptNames(t *testing.T) {
	_, stdout, _ := runCLI("--help")

	for _, want := range []string{"KEBAB_CASE_KEEP", "README*", "Makefile"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout = %q, want it to contain %q", stdout, want)
		}
	}
}
