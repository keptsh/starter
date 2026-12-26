// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 kept contributors

// Command kept-starter is a self-hostable replacement for AWS CodeStar:
// it scaffolds a new project, with CI workflow and Dockerfile, from
// templates embedded in the binary.
package main

import (
	"bytes"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"
)

const version = "0.1.0"

//go:embed all:templates
var templatesFS embed.FS

// descriptions documents each template directory under templates/.
var descriptions = map[string]string{
	"go-api":      "Go HTTP JSON API (standard library) with tests",
	"static-site": "Static HTML/CSS site served by unprivileged nginx",
	"node-api":    "Node.js HTTP JSON API (no dependencies) with node:test tests",
}

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

// Params are the values available inside templates as [[.Name]] etc.
// Templates use [[ ]] delimiters so GitHub Actions ${{ }} stays literal.
type Params struct {
	Name   string // project name
	Module string // Go module path
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

const usage = `kept-starter %s — scaffold a project with CI and a Dockerfile

Usage:
  kept-starter list                         list templates
  kept-starter new <template> <name> [flags] create ./<name> from a template
  kept-starter version

Flags for new:
  -dir <path>      output directory (default ./<name>)
  -module <path>   Go module path for go-api (default example.com/<name>)
`

// run is main without os.Exit, so tests can drive it.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, usage, version)
		return 2
	}
	switch args[0] {
	case "list":
		for _, t := range templateNames() {
			fmt.Fprintf(stdout, "%-12s %s\n", t, descriptions[t])
		}
		return 0
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, "kept-starter", version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprintf(stdout, usage, version)
		return 0
	case "new":
		return cmdNew(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n"+usage, args[0], version)
		return 2
	}
}

func cmdNew(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("new", flag.ContinueOnError)
	fl.SetOutput(stderr)
	dir := fl.String("dir", "", "output directory")
	module := fl.String("module", "", "Go module path")
	// Allow flags before or after the positional arguments.
	var pos []string
	for len(args) > 0 {
		if err := fl.Parse(args); err != nil {
			return 2
		}
		args = fl.Args()
		if len(args) > 0 {
			pos = append(pos, args[0])
			args = args[1:]
		}
	}
	if len(pos) != 2 {
		fmt.Fprintln(stderr, "usage: kept-starter new <template> <name> [-dir path] [-module path]")
		return 2
	}
	p := Params{Name: pos[1], Module: *module}
	if p.Module == "" {
		p.Module = "example.com/" + p.Name
	}
	out := *dir
	if out == "" {
		out = p.Name
	}
	files, err := Generate(pos[0], p, out)
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	for _, f := range files {
		fmt.Fprintln(stdout, "  created", filepath.Join(out, f))
	}
	fmt.Fprintf(stdout, "\n%s is ready in %s\n", p.Name, out)
	return 0
}

func templateNames() []string {
	entries, _ := fs.ReadDir(templatesFS, "templates")
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// Generate renders template tpl into dir and returns the relative paths
// written. Every template file ends in .tmpl, which is stripped. dir must
// not exist or be empty.
func Generate(tpl string, p Params, dir string) ([]string, error) {
	if !validName.MatchString(p.Name) {
		return nil, fmt.Errorf("invalid name %q: use lowercase letters, digits, '.', '-' or '_'", p.Name)
	}
	root := path.Join("templates", tpl)
	if _, ok := descriptions[tpl]; !ok {
		return nil, fmt.Errorf("unknown template %q (available: %s)", tpl, strings.Join(templateNames(), ", "))
	}
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return nil, fmt.Errorf("%s already exists and is not empty", dir)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var written []string
	err := fs.WalkDir(templatesFS, root, func(p0 string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(p0, root+"/"), ".tmpl")
		src, err := templatesFS.ReadFile(p0)
		if err != nil {
			return err
		}
		t, err := template.New(rel).Delims("[[", "]]").Option("missingkey=error").Parse(string(src))
		if err != nil {
			return fmt.Errorf("template %s: %w", rel, err)
		}
		var buf bytes.Buffer
		if err := t.Execute(&buf, p); err != nil {
			return fmt.Errorf("template %s: %w", rel, err)
		}
		dst := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, buf.Bytes(), 0o644); err != nil {
			return err
		}
		written = append(written, rel)
		return nil
	})
	return written, err
}
