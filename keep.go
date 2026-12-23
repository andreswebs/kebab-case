package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// keepEnvVar names the environment variable holding extra names to keep,
// separated like PATH entries.
const keepEnvVar = "KEBAB_CASE_KEEP"

// defaultKeep lists names that tools look up by their exact spelling, so
// renaming them breaks something. Each one is a filepath.Match pattern.
var defaultKeep = []string{
	// project documents
	"README*", "LICENSE*", "LICENCE*", "UNLICENSE*", "COPYING*", "NOTICE*",
	"CHANGELOG*", "CONTRIBUTING*", "CODE_OF_CONDUCT*", "SECURITY*", "AUTHORS*", "CODEOWNERS",
	"VERSION", "AGENTS.md", "CLAUDE.md", "SKILL.md",
	// build and container files
	"Makefile", "Makefile.*", "GNUmakefile", "CMakeLists.txt", "SConstruct",
	"Dockerfile", "Dockerfile.*", "*.Dockerfile", "Containerfile", "Containerfile.*",
	"Vagrantfile", "Jenkinsfile", "Procfile", "Justfile", "Taskfile.*", "Tiltfile",
	"Earthfile", "Caddyfile", "Snakefile", "Doxyfile", "PKGBUILD",
	"Chart.yaml", "Chart.lock",
	// language ecosystems
	"Gemfile", "Gemfile.lock", "Rakefile", "Brewfile",
	"Podfile", "Podfile.lock", "Fastfile", "Appfile", "Package.swift", "Info.plist",
	"Cargo.toml", "Cargo.lock",
	"Pipfile", "Pipfile.lock", "MANIFEST.in", "__*__", "__*__.*",
	"node_modules",
	"META-INF", "WEB-INF", "AndroidManifest.xml",
	"*_test.go",
}

// keepList decides which names are never renamed.
type keepList struct {
	exact map[string]bool
	globs []string
}

// newKeepList builds a keepList from filepath.Match patterns.
func newKeepList(patterns []string) (keepList, error) {
	k := keepList{exact: map[string]bool{}}
	for _, pattern := range patterns {
		if _, err := filepath.Match(pattern, ""); err != nil {
			return keepList{}, fmt.Errorf("bad pattern %q", pattern)
		}
		if strings.ContainsAny(pattern, `*?[\`) {
			k.globs = append(k.globs, pattern)
		} else {
			k.exact[pattern] = true
		}
	}
	return k, nil
}

func (k keepList) has(name string) bool {
	if k.exact[name] {
		return true
	}
	for _, pattern := range k.globs {
		if ok, _ := filepath.Match(pattern, name); ok {
			return true
		}
	}
	return false
}
