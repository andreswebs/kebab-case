package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// rename is one planned change: the entry named from inside dir becomes to.
type rename struct {
	dir, from, to string
	// depth is how far dir is below the filesystem root.
	depth int
}

type planner struct {
	keep    keepList
	planned map[string]bool
	renames []rename
	skipped []string
}

// plan lists the renames the given paths need, without changing anything.
//
// A directory has everything below it renamed, but not itself. Any other path
// is renamed itself. Hidden entries found below a directory are left alone,
// and symbolic links found there are renamed but never followed. An entry
// whose name is in keep is left alone wherever it is found, and so is
// everything below it.
//
// skipped describes every entry left out of renames because renaming it would
// replace another entry or leave it without a name.
func plan(paths []string, keep keepList) (renames []rename, skipped []string, err error) {
	type selection struct {
		dir   string
		names map[string]bool
	}
	p := planner{keep: keep, planned: map[string]bool{}}
	selections := map[string]*selection{}
	var parents []string

	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, nil, err
		}
		if info.IsDir() {
			if err := p.dir(path, nil); err != nil {
				return nil, nil, err
			}
			continue
		}
		parent, err := filepath.Abs(filepath.Dir(path))
		if err != nil {
			return nil, nil, err
		}
		if selections[parent] == nil {
			selections[parent] = &selection{dir: filepath.Dir(path), names: map[string]bool{}}
			parents = append(parents, parent)
		}
		selections[parent].names[filepath.Base(path)] = true
	}

	for _, parent := range parents {
		if p.planned[parent] {
			continue
		}
		if err := p.dir(selections[parent].dir, selections[parent].names); err != nil {
			return nil, nil, err
		}
	}
	return p.renames, p.skipped, nil
}

// dir plans the entries of one directory and then its subdirectories. With
// only set, just the entries it names are renamed and nothing is descended into.
func (p *planner) dir(dir string, only map[string]bool) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if only == nil {
		if p.planned[abs] {
			return nil
		}
		p.planned[abs] = true
	}
	separator := string(filepath.Separator)
	depth := strings.Count(abs, separator)
	if strings.HasSuffix(abs, separator) {
		depth = 0
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	type entry struct {
		name, to string
	}
	var planned []entry
	var subdirs []string
	for _, e := range entries {
		name := e.Name()
		skip := strings.HasPrefix(name, ".")
		if only != nil {
			skip = !only[name]
		}
		if p.keep.has(name) {
			skip = true
		}
		to := name
		if !skip {
			to = newName(name, e.IsDir())
		}
		if strings.TrimSuffix(to, filepath.Ext(to)) == "" && to != name {
			p.skipped = append(p.skipped, fmt.Sprintf("%s: %q has no name left after formatting", dir, name))
			to = name
		}
		planned = append(planned, entry{name: name, to: to})
		if e.IsDir() && !skip && only == nil {
			subdirs = append(subdirs, filepath.Join(dir, name))
		}
	}

	// An entry that keeps its name after a clash can clash with another rename
	// in turn, so repeat until no rename is given up.
	for again := true; again; {
		again = false
		// Keyed by the lowercased final name: on a case-insensitive filesystem
		// two names differing only in case are the same file, and renaming
		// onto one replaces it.
		sharing := map[string][]*entry{}
		var keys []string
		for i := range planned {
			key := strings.ToLower(planned[i].to)
			if sharing[key] == nil {
				keys = append(keys, key)
			}
			sharing[key] = append(sharing[key], &planned[i])
		}
		for _, key := range keys {
			if len(sharing[key]) < 2 {
				continue
			}
			var names []string
			gaveUp := false
			for _, e := range sharing[key] {
				names = append(names, e.name)
				if e.to != e.name {
					e.to = e.name
					gaveUp = true
				}
			}
			if gaveUp {
				p.skipped = append(p.skipped, fmt.Sprintf("%s: %q would all be named %q", dir, names, key))
				again = true
			}
		}
	}

	for _, e := range planned {
		if e.to != e.name {
			p.renames = append(p.renames, rename{dir: dir, from: e.name, to: e.to, depth: depth})
		}
	}

	for _, sub := range subdirs {
		if err := p.dir(sub, nil); err != nil {
			return err
		}
	}
	return nil
}

// newName formats name. A file's extension is lowercased but otherwise kept.
// A directory has no extension, and neither does a name whose last dot is
// followed by several words, such as "Mr. Smith Letter".
func newName(name string, isDir bool) string {
	ext := filepath.Ext(name)
	if isDir || strings.ContainsAny(ext, " \t") {
		ext = ""
	}
	return Format(strings.TrimSuffix(name, ext)) + strings.ToLower(ext)
}

// apply performs the renames and returns every failure.
//
// Directories are handled deepest level first, so a directory is renamed only
// after everything below it, and its planned path is still valid when its
// contents are renamed. Within a level directories run in parallel, while the
// renames inside one directory run in order on a single goroutine.
func apply(renames []rename) []error {
	byDir := map[string][]rename{}
	levels := map[int][]string{}
	for _, r := range renames {
		if _, seen := byDir[r.dir]; !seen {
			levels[r.depth] = append(levels[r.depth], r.dir)
		}
		byDir[r.dir] = append(byDir[r.dir], r)
	}

	depths := make([]int, 0, len(levels))
	for depth := range levels {
		depths = append(depths, depth)
	}
	slices.Sort(depths)
	slices.Reverse(depths)

	var (
		mu   sync.Mutex
		errs []error
	)
	limit := make(chan struct{}, runtime.NumCPU())

	for _, depth := range depths {
		var wg sync.WaitGroup
		for _, dir := range levels[depth] {
			wg.Add(1)
			limit <- struct{}{}
			go func() {
				defer wg.Done()
				defer func() { <-limit }()
				for _, r := range byDir[dir] {
					err := os.Rename(filepath.Join(r.dir, r.from), filepath.Join(r.dir, r.to))
					if err != nil {
						mu.Lock()
						errs = append(errs, err)
						mu.Unlock()
					}
				}
			}()
		}
		wg.Wait()
	}
	return errs
}
